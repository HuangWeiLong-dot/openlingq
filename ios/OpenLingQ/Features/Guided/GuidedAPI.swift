import Foundation

/// What the lesson player asks of the server. The session does it for real;
/// tests stand in for it.
@MainActor protocol GuidedBackend: AnyObject {
    func startAttempt(_ start: PlayRequest) async throws(APIError) -> AttemptProgress
    func answer(attempt: Int, exercise: Int, _ draft: AnswerDraft) async throws(APIError) -> AnswerResult
    /// Nil when the server can't be reached: the completion waits in the offline queue.
    /// `finishedAt` goes with it, so a lesson sent later counts on the day it was finished.
    func complete(attempt: Int, finishedAt: Date) async throws(APIError) -> GuidedCompletion?
    /// Forgets the attempt in progress once it is finished.
    func forgetAttempt(_ start: PlayRequest)
}

/// A lesson to play, or a unit's test to take.
enum PlayRequest: Hashable, Identifiable, Sendable {
    case lesson(Int)
    case test(unit: Int)

    var id: String { cacheKey }

    /// Where the attempt in progress is remembered, to carry on after a restart.
    var cacheKey: String {
        switch self {
        case .lesson(let id): "guided-attempt-lesson-\(id)"
        case .test(let unit): "guided-attempt-test-\(unit)"
        }
    }
}

extension Session {
    // The course texts come in the interface language, so their cache is kept by it.
    static func guidedPathKey(_ slug: String, language: String = APIClient.acceptLanguage) -> String {
        "guided-path-\(slug)-\(language)"
    }
    static func guidedCatalogueKey(language: String = APIClient.acceptLanguage) -> String { "guided-\(language)" }

    /// The user's time zone, so "today" on the server is today here.
    static var timeZone: String { TimeZone.current.identifier }

    /// Finishing an attempt, with the time zone and when it was finished: RFC 3339
    /// with the offset of `zone`, such as 2026-12-17T23:40:00+01:00.
    nonisolated static func completion(attempt: Int, finishedAt: Date, zone: TimeZone = .current) -> Endpoint {
        struct Body: Encodable { let timeZone: String; let finishedAt: String }
        let format = ISO8601DateFormatter()
        format.formatOptions = [.withInternetDateTime]
        format.timeZone = zone
        let body = Body(timeZone: zone.identifier, finishedAt: format.string(from: finishedAt))
        return .send("POST", "guided/attempts/\(attempt)/completion", body)
    }

    func guidedCatalogue() async throws(APIError) -> GuidedCatalogue {
        try await fetch(.get("guided"), cacheKey: Self.guidedCatalogueKey())
    }

    func guidedPath(_ slug: String) async throws(APIError) -> GuidedPath {
        try await fetch(.get("guided/courses/\(slug)"), cacheKey: Self.guidedPathKey(slug))
    }

    /// Sets the daily goal, or queues it offline. Returns the stats with the new goal when sent.
    func setDailyGoal(_ goal: Int) async -> StudyStats? {
        struct Body: Encodable { let dailyGoal: Int; let timeZone: String }
        let data = await write(.send("PUT", "guided/goal", Body(dailyGoal: goal, timeZone: Self.timeZone)))
        return data.flatMap { try? JSON.decoder.decode(StudyStats.self, from: $0) }
    }

    /// Opens a completed unit's reading as a lesson of the library.
    func openReading(unit: Int) async throws(APIError) -> Lesson {
        struct Empty: Encodable {}
        return try await send(.send("POST", "guided/units/\(unit)/reading", Empty()))
    }
}

extension Session: GuidedBackend {
    /// Carries on the attempt left unfinished for this lesson or test, or starts a new one.
    func startAttempt(_ start: PlayRequest) async throws(APIError) -> AttemptProgress {
        struct Saved: Codable { let id: Int }
        if let saved: Saved = cache.load(start.cacheKey),
           let progress: AttemptProgress = try? await send(.get("guided/attempts/\(saved.id)")),
           !progress.finished {
            return progress
        }
        struct Body: Encodable { var lessonId: Int?; var unitId: Int? }
        let body = switch start {
        case .lesson(let id): Body(lessonId: id)
        case .test(let unit): Body(unitId: unit)
        }
        let attempt: Attempt = try await send(.send("POST", "guided/attempts", body))
        cache.save(Saved(id: attempt.id), start.cacheKey)
        return AttemptProgress(attempt: attempt, answers: [], finished: false)
    }

    func answer(attempt: Int, exercise: Int, _ draft: AnswerDraft) async throws(APIError) -> AnswerResult {
        struct Body: Encodable {
            let exerciseId: Int
            let answer: String?
            let pairs: [[String]]?
            let mistakes: Int?
            let skipped: Bool?
        }
        let body = Body(exerciseId: exercise, answer: draft.answer, pairs: draft.pairs, mistakes: draft.mistakes, skipped: draft.skipped)
        return try await send(.send("POST", "guided/attempts/\(attempt)/answers", body))
    }

    /// Finishing is safe to send again, so offline it waits in the queue like other writes,
    /// with the time it was finished.
    func complete(attempt: Int, finishedAt: Date) async throws(APIError) -> GuidedCompletion? {
        let endpoint = Self.completion(attempt: attempt, finishedAt: finishedAt)
        do {
            let completion: GuidedCompletion = try await send(endpoint)
            vocabularyRevision += 1
            return completion
        } catch {
            guard error.isRetryable else { throw error }
            await queue.enqueue(PendingWrite(endpoint))
            pendingWrites = await queue.pending.count
            return nil
        }
    }

    func forgetAttempt(_ start: PlayRequest) {
        cache.remove(start.cacheKey)
    }
}
