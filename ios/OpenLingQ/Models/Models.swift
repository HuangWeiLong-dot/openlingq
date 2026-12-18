import Foundation

struct Language: Codable, Hashable, Identifiable, Sendable {
    let code: String
    let name: String
    let spaceless: Bool
    let rtl: Bool

    var id: String { code }

    /// The language's name in the user's own language, falling back to the server's English name.
    var localizedName: String {
        Locale.current.localizedString(forLanguageCode: code)?.localizedCapitalized ?? name
    }
}

struct Instance: Codable, Sendable {
    let name: String
    let registration: Bool
    /// Missing from servers older than Sign in with Google, and from instances saved by older versions of the app.
    let providers: Providers?
    let languages: [Language]
    /// Desert Ant Labs' on-device models. Missing from older servers, which leave them on.
    let desertant: DesertAntSettings?

    struct Providers: Codable, Sendable {
        let google: Bool
    }

    struct DesertAntSettings: Codable, Sendable {
        let enabled: Bool?
        let apiKey: String?
    }

    /// How to read text aloud. Missing from older servers.
    let speech: Speech?

    struct Speech: Codable, Sendable {
        let phonon: [PhononLanguage]
    }

    /// A language Gradium's Phonon can speak, with its checkpoint's files.
    struct PhononLanguage: Codable, Sendable {
        struct Files: Codable, Sendable {
            let config: URL
            let tokenizer: URL
            let weightsQ8: URL
            /// The base URL, ending in a slash, of an exported Core ML bundle: it serves
            /// `bundle.json` and every file that lists at the same relative paths, which is
            /// what `PhononModels.download(from:to:)` fetches and what Phonon runs on iOS.
            /// Missing when the server has no bundle for the language (or is older): then
            /// the app reads with the system's voices.
            let coreml: URL?
        }

        struct Voice: Codable, Sendable {
            let name: String
            let url: URL
        }

        let language: String
        let model: String
        let license: String
        let files: Files
        let voice: Voice
    }

    /// The Core ML bundles of the languages Phonon can speak on this device, with the
    /// voice to speak with (one of the bundle's own voices).
    var phononModels: [String: PhononModel] {
        Dictionary((speech?.phonon ?? []).compactMap { entry in
            entry.files.coreml.map { (entry.language, PhononModel(bundle: $0, voice: entry.voice.name)) }
        }, uniquingKeysWith: { first, _ in first })
    }

    /// Whether the server lets the app run Desert Ant's on-device models.
    var runsOnDeviceModels: Bool { desertant?.enabled ?? true }

    /// Whether the server offers Sign in with Google.
    var offersGoogle: Bool { providers?.google ?? false }

    func language(_ code: String?) -> Language? {
        languages.first { $0.code == code }
    }
}

struct User: Codable, Equatable, Sendable {
    let id: Int
    let name: String
    let email: String
    let studyLanguage: String?
}

struct Profile: Codable, Sendable {
    let user: User
    let due: Int
}

struct SignedIn: Decodable, Sendable {
    let token: String
    let user: User
}

struct Stats: Codable, Sendable {
    struct Day: Codable, Hashable, Sendable {
        let day: String
        let total: Int

        var date: Date? {
            try? Date.ISO8601FormatStyle().year().month().day().parse(day)
        }
    }

    var known: Int
    var learning: Int
    var due: Int
    var lessons: Int
    var completed: Int
    var reviewedToday: Int
    var history: [Day]
}

struct Dashboard: Codable, Sendable {
    var stats: Stats?
    var recent: [Lesson]
    /// XP, the daily goal and the streak. Missing from servers without guided courses.
    var study: StudyStats?
    /// The guided course played last in the study language.
    var guided: CourseProgress?
}

enum LessonKind: String, Codable, Sendable {
    case text, article, book, youtube, audio

    init(from decoder: Decoder) throws {
        self = LessonKind(rawValue: try decoder.singleValueContainer().decode(String.self)) ?? .text
    }

    var symbol: String {
        switch self {
        case .text: "doc.plaintext"
        case .article: "newspaper"
        case .book: "book.closed"
        case .youtube: "play.rectangle"
        case .audio: "waveform"
        }
    }
}

enum LessonStatus: String, Codable, Sendable {
    case ready, processing, failed

    init(from decoder: Decoder) throws {
        self = LessonStatus(rawValue: try decoder.singleValueContainer().decode(String.self)) ?? .ready
    }
}

struct Course: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    let language: String
    var title: String
    var author: String?
    var lessonsCount: Int?
    var updatedAt: Date?
}

struct Lesson: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    var courseId: Int?
    var position: Int?
    let language: String
    var title: String
    var kind: LessonKind
    var status: LessonStatus
    var error: String?
    var sourceUrl: String?
    var youtubeId: String?
    var openedAt: Date?
    var completedAt: Date?
    var createdAt: Date?
    var sentencesCount: Int?
    var course: Course?
}

struct Library: Codable, Sendable {
    var lessons: [Lesson]
    var courses: [Course]
}

struct CourseDetail: Codable, Sendable {
    var course: Course
    var lessons: [Lesson]
}

struct Sentence: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    let position: Int
    let paragraph: Int
    let text: String
    let startMs: Int?
    let endMs: Int?
}

enum TermStatus: String, Codable, CaseIterable, Sendable {
    case learning, known, ignored
}

/// A word's status in the reader: new means the user hasn't marked it yet.
enum WordStatus: Hashable, Sendable {
    case new
    case saved(TermStatus)

    static let learning = WordStatus.saved(.learning)
    static let known = WordStatus.saved(.known)
    static let ignored = WordStatus.saved(.ignored)
}

/// A word as the reader shows it: its text is lowercased, without surrounding punctuation.
struct TermView: Codable, Hashable, Sendable {
    var id: Int
    var text: String
    var status: TermStatus
    var meaning: String?
    var lemma: String?
}

struct Neighbour: Codable, Hashable, Sendable {
    let id: Int
    let title: String
}

struct Reader: Codable, Sendable {
    var lesson: Lesson
    var sentences: [Sentence]
    var terms: [TermView]
    var language: Language
    var hasAudio: Bool
    var previous: Neighbour?
    var next: Neighbour?
}

struct Term: Codable, Hashable, Identifiable, Sendable {
    /// The root form a term links to; only the fields the app shows.
    struct Lemma: Codable, Hashable, Sendable {
        let id: Int
        let text: String
        var meaning: String?
    }

    let id: Int
    var lemmaId: Int?
    let language: String
    let text: String
    var status: TermStatus
    var meaning: String?
    var context: String?
    var srsInterval: Int?
    var srsReps: Int?
    var dueAt: Date?
    var lemma: Lemma?
    /// Sentences mined for this card; reviews hide the phrase in one of them.
    var sentences: [MinedSentence]?

    /// The mined sentence to practise with: each review takes the next one, as on the web.
    var clozeSentence: MinedSentence? {
        let sorted = (sentences ?? []).sorted { $0.id < $1.id }
        return sorted.isEmpty ? nil : sorted[(srsReps ?? 0) % sorted.count]
    }
}

/// A sentence saved for review, from a lesson or written by the learner.
struct MinedSentence: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    var termId: Int?
    let text: String
    /// The words to hide, exactly as the sentence writes them.
    let phrase: String
    var translation: String?
    var own: Bool?

    /// Where the phrase is in the sentence, if it's there.
    var phraseRange: Range<String.Index>? {
        phrase.isEmpty ? nil : text.range(of: phrase)
    }

    /// The sentence with its phrase replaced by a placeholder; unchanged when the phrase isn't in it.
    func blanked(with placeholder: String) -> String {
        guard let range = phraseRange else { return text }
        return text.replacingCharacters(in: range, with: placeholder)
    }
}

struct Mined: Decodable, Sendable {
    let sentence: MinedSentence
    let term: TermView
}

struct TermsPage: Codable, Sendable {
    var data: [Term]
    let currentPage: Int
    let lastPage: Int
    let total: Int
}

struct LookupEntry: Codable, Sendable {
    struct Definition: Codable, Hashable, Sendable {
        let partOfSpeech: String?
        let text: String?
    }

    let lemma: String?
    let definitions: [Definition]
    /// The root form's definitions, when the word is an inflected form.
    var lemmaDefinitions: [Definition] = []

    private enum CodingKeys: String, CodingKey { case lemma, definitions, lemmaDefinitions }

    init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        lemma = try container.decodeIfPresent(String.self, forKey: .lemma)
        definitions = try container.decode([Definition].self, forKey: .definitions)
        lemmaDefinitions = try container.decodeIfPresent([Definition].self, forKey: .lemmaDefinitions) ?? []
    }
}

struct ReviewSession: Codable, Sendable {
    var cards: [Term]
}

struct Completion: Codable, Sendable {
    let known: Int
}

/// Where a language's Phonon bundle is served, and which of its voices speaks.
struct PhononModel: Equatable, Sendable {
    let bundle: URL
    let voice: String
}
