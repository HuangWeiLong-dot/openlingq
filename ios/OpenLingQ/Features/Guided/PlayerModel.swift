import Foundation
import Observation

/// The exercises still to play: those not answered yet, then the ones missed
/// on the first try in a lesson, which come back once at the end. Starting
/// from the answers already given lets a lesson carry on after a restart: the
/// server's `due_again` says which come back, and for an older server without
/// it, a lesson's exercises with one answer so far, and that one wrong.
struct PlayQueue: Equatable, Sendable {
    var exercises: [Exercise]
    /// Exercises answered before this queue was made.
    var done: Int
    /// Where the retry round starts in `exercises`.
    var retryFrom: Int

    init(_ attempt: Attempt, answers: [GivenAnswer], dueAgain: [Int]? = nil) {
        let given = Dictionary(grouping: answers, by: \.exerciseId)
        let fresh = attempt.exercises.filter { given[$0.id] == nil }
        let again: [Exercise] = if let dueAgain {
            dueAgain.compactMap { id in attempt.exercises.first { $0.id == id } }
        } else if attempt.kind == .lesson {
            attempt.exercises.filter { given[$0.id]?.count == 1 && given[$0.id]?.first?.verdict == .wrong }
        } else {
            []
        }
        exercises = fresh + again
        done = attempt.exercises.count - fresh.count
        retryFrom = fresh.count
    }
}

/// Plays one lesson or unit test: the intro, each exercise and its verdict,
/// the retry round, then the results.
@MainActor @Observable
final class PlayerModel {
    enum Phase: Equatable {
        case loading
        /// The lesson's tip and new words.
        case intro
        case playing
        /// Every exercise is answered: sending the completion.
        case finishing
        case results(GuidedCompletion)
        /// Finished offline: the completion is sent when the network is back.
        case savedOffline
        case failed(String)

        static func == (lhs: Phase, rhs: Phase) -> Bool {
            switch (lhs, rhs) {
            case (.loading, .loading), (.intro, .intro), (.playing, .playing), (.finishing, .finishing), (.savedOffline, .savedOffline): true
            case (.results(let a), .results(let b)): a.attemptId == b.attemptId
            case (.failed(let a), .failed(let b)): a == b
            default: false
            }
        }
    }

    private(set) var request: PlayRequest
    private(set) var phase: Phase = .loading
    private(set) var attempt: Attempt?
    private(set) var queue: [Exercise] = []
    private(set) var position = 0
    private(set) var initialDone = 0
    private(set) var retryFrom = 0
    /// The verdict on the exercise on screen, once checked.
    private(set) var result: AnswerResult?
    private(set) var sending = false
    /// Why the last answer didn't go through; the learner can check again.
    private(set) var error: String?
    /// Counts turns, so an exercise that comes back gets a fresh view.
    private(set) var turn = 0
    /// When the last exercise was answered: sent with the completion, even when
    /// it waits offline, so the lesson counts on the day it was finished.
    private(set) var finishedAt: Date?

    @ObservationIgnored private let backend: GuidedBackend

    init(_ request: PlayRequest, backend: GuidedBackend) {
        self.request = request
        self.backend = backend
    }

    var current: Exercise? { queue.indices.contains(position) ? queue[position] : nil }
    /// The number of the exercise on screen, from 1.
    var number: Int { initialDone + position + 1 }
    var total: Int { initialDone + queue.count }
    var progress: Double { Double(initialDone + position) / Double(max(1, total)) }
    var inRetryRound: Bool { position >= retryFrom }

    var title: String {
        guard let attempt else { return "" }
        if attempt.kind == .test { return String(localized: "Unit test: \(attempt.unit.title)") }
        return attempt.lesson?.title ?? attempt.unit.title
    }

    // MARK: Flow

    func load() async {
        phase = .loading
        finishedAt = nil
        do {
            let progress = try await backend.startAttempt(request)
            attempt = progress.attempt
            let queue = PlayQueue(progress.attempt, answers: progress.answers, dueAgain: progress.dueAgain)
            self.queue = queue.exercises
            initialDone = queue.done
            retryFrom = queue.retryFrom
            position = 0
            result = nil
            error = nil
            turn += 1
            if progress.finished || queue.exercises.isEmpty {
                await finish()
            } else if progress.attempt.kind == .lesson && progress.answers.isEmpty {
                phase = .intro
            } else {
                phase = .playing
            }
        } catch {
            phase = .failed(error.localizedDescription)
        }
    }

    func begin() {
        phase = .playing
    }

    /// Sends the answer to the exercise on screen; the server checks it.
    func submit(_ draft: AnswerDraft) async {
        guard let attempt, let exercise = current, result == nil, !sending else { return }
        sending = true
        error = nil
        defer { sending = false }
        do {
            let verdict = try await backend.answer(attempt: attempt.id, exercise: exercise.id, draft)
            result = verdict
            if verdict.retry { queue.append(exercise) }
        } catch {
            self.error = String(localized: "That didn't go through. Check your connection and try again.")
        }
    }

    /// Goes on after a verdict: to the next exercise, or to the results.
    func next() async {
        guard result != nil else { return }
        result = nil
        error = nil
        position += 1
        turn += 1
        if current == nil { await finish() }
    }

    func finish() async {
        guard let attempt else { return }
        phase = .finishing
        // Trying again after a failure keeps the time it was finished.
        let finishedAt = finishedAt ?? Date()
        self.finishedAt = finishedAt
        do {
            if let completion = try await backend.complete(attempt: attempt.id, finishedAt: finishedAt) {
                phase = .results(completion)
            } else {
                phase = .savedOffline
            }
            backend.forgetAttempt(request)
        } catch {
            phase = .failed(String(localized: "That didn't go through. Check your connection and try again."))
        }
    }

    /// Plays the next lesson in the same player, from the results.
    func play(_ next: PlayRequest) async {
        request = next
        attempt = nil
        queue = []
        await load()
    }
}

// MARK: Exercise helpers

/// A stable shuffle, so a pair's two halves don't line up and stay put on redraw.
func stableShuffle<T>(_ items: [T], seed: Int) -> [T] {
    var out = items
    var state = UInt64(max(1, seed))
    for i in stride(from: out.count - 1, to: 0, by: -1) {
        state = (state &* 1_103_515_245 &+ 12345) % 2_147_483_648
        let j = Int(state % UInt64(i + 1))
        out.swapAt(i, j)
    }
    return out
}

/// Matching: pick a word, then its meaning, in either order. A right pair
/// stays matched; a wrong one counts as a mistake.
struct MatchBoard: Equatable, Sendable {
    enum Side: Int, Sendable { case word, meaning }

    struct Pick: Equatable, Sendable {
        let side: Side
        let text: String
    }

    let pairs: [[String]]
    let words: [String]
    let meanings: [String]
    private(set) var selected: Pick?
    private(set) var matched: [[String]] = []
    private(set) var mistakes = 0
    /// The last wrong pair, to say what went wrong.
    private(set) var miss: (word: String, meaning: String)?

    init(pairs: [[String]], seed: Int) {
        self.pairs = pairs.filter { $0.count == 2 }
        words = stableShuffle(self.pairs.map { $0[0] }, seed: seed)
        meanings = stableShuffle(self.pairs.map { $0[1] }, seed: seed * 7 + 3)
    }

    var isComplete: Bool { !pairs.isEmpty && matched.count == pairs.count }

    func isMatched(_ side: Side, _ text: String) -> Bool {
        matched.contains { $0[side.rawValue] == text }
    }

    /// Picks one side; with the other side picked, tries the pair.
    mutating func choose(_ side: Side, _ text: String) {
        miss = nil
        guard !isMatched(side, text) else { return }
        guard let first = selected, first.side != side else {
            selected = Pick(side: side, text: text)
            return
        }
        selected = nil
        let pair = side == .meaning ? [first.text, text] : [text, first.text]
        if pairs.contains(pair) {
            matched.append(pair)
        } else {
            mistakes += 1
            miss = (pair[0], pair[1])
        }
    }

    var answer: AnswerDraft { AnswerDraft(pairs: matched, mistakes: mistakes) }

    static func == (lhs: MatchBoard, rhs: MatchBoard) -> Bool {
        lhs.pairs == rhs.pairs && lhs.selected == rhs.selected && lhs.matched == rhs.matched && lhs.mistakes == rhs.mistakes
            && lhs.miss?.word == rhs.miss?.word && lhs.miss?.meaning == rhs.miss?.meaning
    }
}

/// Building a sentence from tiles: a tile moves to the sentence, and back.
struct WordBank: Equatable, Sendable {
    let tiles: [String]
    /// Indices into `tiles`, in the sentence's order.
    private(set) var chosen: [Int] = []

    init(tiles: [String]) { self.tiles = tiles }

    func isUsed(_ index: Int) -> Bool { chosen.contains(index) }

    mutating func add(_ index: Int) {
        guard tiles.indices.contains(index), !isUsed(index) else { return }
        chosen.append(index)
    }

    /// Takes the word at `position` of the sentence back to the bank.
    mutating func remove(at position: Int) {
        guard chosen.indices.contains(position) else { return }
        chosen.remove(at: position)
    }

    var sentence: String { chosen.map { tiles[$0] }.joined(separator: " ") }
    var answer: AnswerDraft? { chosen.isEmpty ? nil : .text(sentence) }
}

/// A gap's sentence, split around its `___`.
struct GapText: Equatable, Sendable {
    static let marker = "___"
    let before: String
    let after: String

    init(_ text: String) {
        if let range = text.range(of: Self.marker) {
            before = String(text[..<range.lowerBound])
            after = String(text[range.upperBound...])
        } else {
            before = text
            after = ""
        }
    }

    /// The sentence with the gap filled, or with a placeholder.
    func filled(with word: String?) -> String {
        before + (word ?? "…") + after
    }
}
