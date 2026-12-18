import Foundation
import Observation

struct TokenizedSentence: Identifiable, Sendable {
    let index: Int
    let sentence: Sentence
    let tokens: [Token]

    var id: Int { sentence.id }
}

/// A tapped word: which sentence, which token.
struct WordSelection: Hashable {
    let sentence: Int
    let token: Int
}

@MainActor @Observable
final class ReaderModel {
    let session: Session
    private(set) var lessonID: Int
    private(set) var reader: Reader?
    private(set) var sentences: [TokenizedSentence] = []
    /// Sentence indexes grouped by paragraph; one sentence per group when timed.
    private(set) var paragraphs: [[Int]] = []
    private(set) var terms: [String: TermView] = [:]
    private(set) var uniqueWords: [String] = []
    private(set) var loadError: String?
    private(set) var completed = false
    /// How many words finishing the lesson just made known, shown briefly.
    var justFinished: Int?
    var selection: WordSelection?
    private(set) var lookups: [String: LookupEntry] = [:]

    init(session: Session, lessonID: Int) {
        self.session = session
        self.lessonID = lessonID
    }

    private var cacheKey: String { "reader-\(lessonID)" }
    var lesson: Lesson? { reader?.lesson }
    var language: Language? { reader?.language }
    var timed: Bool { reader?.sentences.contains { $0.startMs != nil } ?? false }
    var joiner: String { language?.spaceless == true ? "" : " " }

    func status(of key: String) -> WordStatus {
        terms[key].map { .saved($0.status) } ?? .new
    }

    var newWords: [String] { uniqueWords.filter { terms[$0] == nil } }

    /// The share of the lesson's words that are known or ignored, as on the web.
    var knownShare: Double {
        guard !uniqueWords.isEmpty else { return 0 }
        let learning = uniqueWords.filter { terms[$0]?.status == .learning }.count
        return Double(uniqueWords.count - newWords.count - learning) / Double(uniqueWords.count)
    }

    // MARK: Loading

    func open(_ id: Int) async {
        guard id != lessonID else { return }
        lessonID = id
        reader = nil
        sentences = []
        paragraphs = []
        terms = [:]
        selection = nil
        loadError = nil
        await load()
    }

    func load() async {
        if reader == nil, let cached: Reader = session.cache.load(cacheKey) {
            await apply(cached)
        }
        do {
            let fresh: Reader = try await session.fetch(.get("lessons/\(lessonID)"), cacheKey: cacheKey)
            await apply(fresh)
            loadError = nil
            // Phonon's voice for the language downloads while one reads.
            Speaker.shared.prepare(fresh.lesson.language)
        } catch {
            if reader == nil { loadError = error.localizedDescription }
        }
    }

    /// Polls a lesson that's still being imported until it's ready or failed.
    func waitUntilProcessed() async {
        while lesson?.status == .processing, !Task.isCancelled {
            try? await Task.sleep(for: .seconds(2.5))
            await load()
        }
    }

    private func apply(_ reader: Reader) async {
        let language = reader.lesson.language
        let timed = reader.sentences.contains { $0.startMs != nil }
        let sentences = await Task.detached(priority: .userInitiated) {
            reader.sentences.enumerated().map { index, sentence in
                TokenizedSentence(index: index, sentence: sentence, tokens: Tokenizer.tokenize(sentence.text, language: language))
            }
        }.value

        var paragraphs: [[Int]] = []
        for item in sentences {
            if timed || paragraphs.isEmpty || sentences[item.index - 1].sentence.paragraph != item.sentence.paragraph {
                paragraphs.append([])
            }
            paragraphs[paragraphs.count - 1].append(item.index)
        }

        var seen = Set<String>()
        uniqueWords = sentences.flatMap(\.tokens).compactMap { token in
            token.isWord && seen.insert(token.key).inserted ? token.key : nil
        }
        self.sentences = sentences
        self.paragraphs = paragraphs
        terms = Dictionary(reader.terms.map { ($0.text, $0) }, uniquingKeysWith: { _, last in last })
        completed = reader.lesson.completedAt != nil
        self.reader = reader
    }

    // MARK: Words

    var selectedKey: String? {
        guard let selection, sentences.indices.contains(selection.sentence) else { return nil }
        let tokens = sentences[selection.sentence].tokens
        return tokens.indices.contains(selection.token) ? tokens[selection.token].key : nil
    }

    var selectedContext: String? {
        selection.map { sentences[$0.sentence].sentence.text }
    }

    /// The selected word as the sentence writes it, the phrase a mined sentence hides.
    var selectedPhrase: String? {
        guard let selection, sentences.indices.contains(selection.sentence) else { return nil }
        let tokens = sentences[selection.sentence].tokens
        return tokens.indices.contains(selection.token) ? tokens[selection.token].text : nil
    }

    func select(sentence: Int, token: Int) {
        let next = WordSelection(sentence: sentence, token: token)
        selection = selection == next ? nil : next
        if selection != nil { Haptics.selection() }
    }

    /// Selects the first place a word appears, for debug launches.
    func select(word key: String) {
        for item in sentences {
            if let token = item.tokens.firstIndex(where: { $0.key == key }) {
                selection = WordSelection(sentence: item.index, token: token)
                return
            }
        }
    }

    /// Saves a word's status and, when given, its meaning. Every occurrence
    /// recolors at once; the server's answer arrives later or is queued offline.
    func save(_ key: String, status: TermStatus, meaning: String? = nil, context: String?) async {
        let current = terms[key]
        let changed = current?.status != status
        terms[key] = TermView(
            id: current?.id ?? 0,
            text: key,
            status: status,
            meaning: meaning.map { $0.isEmpty ? nil : $0 } ?? current?.meaning,
            lemma: current?.lemma
        )
        if changed { Haptics.impact() }
        persist()

        struct Body: Encodable {
            let language, text: String
            let status: TermStatus
            let meaning: String?
            let context: String?
        }
        guard let lesson else { return }
        let body = Body(language: lesson.language, text: key, status: status, meaning: meaning, context: context)
        if let data = await session.write(.send("POST", "terms", body)),
           let saved = try? JSON.decoder.decode(TermView.self, from: data) {
            terms[saved.text] = saved
            // Other forms of the same root share its status, as on the web.
            if let lemma = saved.lemma {
                for (other, term) in terms where term.lemma == lemma || other == lemma {
                    terms[other]?.status = saved.status
                }
            }
            persist()
        }
        session.vocabularyRevision += 1
    }

    /// Forgets a word, so it shows as new again.
    func forget(_ key: String) async {
        guard let term = terms.removeValue(forKey: key) else { return }
        Haptics.impact()
        persist()
        if term.id > 0 {
            await session.write(.delete("terms/\(term.id)"))
        }
        session.vocabularyRevision += 1
    }

    /// Saves the sentence a word was read in for review, which starts
    /// learning the word. Offline it's queued; returns false when refused.
    func mine(_ key: String, phrase: String, sentence: String, translation: String) async -> Bool {
        guard let lesson else { return false }
        let current = terms[key]
        if current?.status != .learning {
            terms[key] = TermView(id: current?.id ?? 0, text: key, status: .learning, meaning: current?.meaning, lemma: current?.lemma)
            Haptics.impact()
        }

        struct Body: Encodable {
            let language, text, sentence, phrase: String
            let translation: String?
        }
        let typed = translation.trimmingCharacters(in: .whitespacesAndNewlines)
        let body = Body(language: lesson.language, text: key, sentence: sentence, phrase: phrase, translation: typed.isEmpty ? nil : typed)
        do {
            if let data = try await session.writeOrThrow(.send("POST", "sentences", body)),
               let mined = try? JSON.decoder.decode(Mined.self, from: data) {
                terms[mined.term.text] = mined.term
            }
        } catch {
            terms[key] = current
            return false
        }
        persist()
        session.vocabularyRevision += 1
        return true
    }

    func lookup(_ key: String) async -> LookupEntry? {
        if let entry = lookups[key] { return entry }
        guard let lesson else { return nil }
        var query: [String: String?] = ["language": lesson.language, "word": key]
        if let lemma = terms[key]?.lemma, !lemma.isEmpty { query["lemma"] = lemma }
        let entry: LookupEntry? = try? await session.client.send(.get("lookup", query: query))
        lookups[key] = entry
        return entry
    }

    /// Reads a word aloud: with Phonon where its voice is downloaded, else the system's voice.
    func speak(_ text: String) {
        guard let language = lesson?.language else { return }
        Speaker.shared.speak(text, language: language)
    }

    // MARK: Finishing

    /// Marks the words still new as known and the lesson as finished.
    func finish() async {
        let words = newWords
        for key in words {
            terms[key] = TermView(id: 0, text: key, status: .known)
        }
        completed = true
        reader?.lesson.completedAt = Date()
        persist()
        Haptics.success()

        struct Body: Encodable { let words: [String] }
        var known = words.count
        if let data = await session.write(.send("POST", "lessons/\(lessonID)/completion", Body(words: words))),
           let completion = try? JSON.decoder.decode(Completion.self, from: data) {
            known = completion.known
        }
        justFinished = known
        session.vocabularyRevision += 1
    }

    private func persist() {
        guard var reader else { return }
        reader.terms = Array(terms.values)
        session.cache.save(reader, cacheKey)
    }
}
