import SwiftUI
import UniformTypeIdentifiers

/// Paste a text, or import an article, a YouTube video or a recording.
struct ImportView: View {
    var onCreate: (Lesson) -> Void

    enum Source: String, CaseIterable, Identifiable {
        case text, article, youtube, audio
        var id: Self { self }

        var label: LocalizedStringKey {
            switch self {
            case .text: "Text"
            case .article: "Article"
            case .youtube: "YouTube"
            case .audio: "Audio"
            }
        }
    }

    @Environment(Session.self) private var session
    @Environment(\.dismiss) private var dismiss
    @State private var source: Source = .text
    @State private var title = ""
    @State private var text = ""
    @State private var url = ""
    @State private var language = ""
    @State private var submitting = false
    @State private var fieldErrors: [String: [String]] = [:]
    @State private var error: String?
    @State private var audioFile: URL?
    @State private var pickingAudio = false
    @State private var phase: Phase?
    @State private var suggestedLanguage: String?
    @AppStorage(OnDevice.transcribeKey) private var transcribeOnDevice = true
    @AppStorage(OnDevice.detectLanguageKey) private var detectLanguage = true

    /// Where an audio import is.
    enum Phase: Equatable {
        case downloading(Double), transcribing(Double), uploading
    }

    /// The server's limit on recordings.
    private static let maxAudioBytes = 100 << 20

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    Picker("Source", selection: $source) {
                        ForEach(Source.allCases) { Text($0.label).tag($0) }
                    }
                    .pickerStyle(.segmented)
                    .listRowBackground(Color.clear)
                    .listRowInsets(EdgeInsets())
                } footer: {
                    Text(description).padding(.top, 6)
                }

                switch source {
                case .text:
                    Section {
                        TextField("Title", text: $title)
                            .accessibilityIdentifier("import-title")
                        fieldError("title")
                    }
                    Section {
                        TextField("Text", text: $text, axis: .vertical)
                            .lineLimit(8...20)
                            .accessibilityIdentifier("import-text")
                        fieldError("text")
                    } footer: {
                        Text("Each line break starts a new paragraph.")
                    }
                case .audio:
                    Section {
                        TextField("Title", text: $title)
                            .accessibilityIdentifier("import-title")
                        fieldError("title")
                    }
                    Section {
                        Button {
                            pickingAudio = true
                        } label: {
                            Label {
                                if let audioFile {
                                    Text(verbatim: audioFile.lastPathComponent).lineLimit(1)
                                } else {
                                    Text("Choose a recording")
                                }
                            } icon: {
                                Image(systemName: "waveform")
                            }
                        }
                        .disabled(submitting)
                        .accessibilityIdentifier("import-audio")
                        fieldError("audio")
                    } header: {
                        Text("Recording")
                    } footer: {
                        Text("A podcast episode or any recording, up to 100 MB.")
                    }
                    if session.instance.runsOnDeviceModels {
                        transcriptionSection
                    }
                case .article, .youtube:
                    Section {
                        TextField(source == .article ? "https://example.com/article" : "https://www.youtube.com/watch?v=…", text: $url)
                            .keyboardType(.URL)
                            .textContentType(.URL)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                            .accessibilityIdentifier("import-url")
                        fieldError("url")
                    } header: {
                        Text(source == .article ? "Article address" : "YouTube link")
                    } footer: {
                        Text(source == .article ? "Takes a few seconds." : "Needs subtitles in that language.")
                    }
                }

                Section {
                    Picker("Language", selection: $language) {
                        ForEach(session.instance.languages.sorted { $0.localizedName < $1.localizedName }) { language in
                            Text(language.localizedName).tag(language.code)
                        }
                    }
                    fieldError("language")
                    languageSuggestion
                }
            }
            .navigationTitle("Import")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel") { dismiss() }
                        .disabled(submitting)
                }
                ToolbarItem(placement: .confirmationAction) {
                    if submitting {
                        ProgressView()
                    } else {
                        Button(submitLabel, action: submit)
                            .disabled(!canSubmit)
                            .accessibilityIdentifier("import-submit")
                    }
                }
            }
            .onAppear {
                if language.isEmpty { language = session.user.studyLanguage ?? "" }
            }
            .task(id: text) { await suggestLanguage() }
            .fileImporter(isPresented: $pickingAudio, allowedContentTypes: [.audio, .mpeg4Movie, .movie]) { result in
                if case .success(let url) = result { pickAudio(url) }
            }
            .errorAlert($error)
        }
        .interactiveDismissDisabled(submitting)
        .presentationDragIndicator(.visible)
    }

    private var description: LocalizedStringKey {
        switch source {
        case .text: "Anything you want to read: a song, a story, an email."
        case .article: "We keep the article and drop menus, ads and comments."
        case .youtube: "Its subtitles become the lesson, synced to the video sentence by sentence."
        case .audio: "We transcribe it, and the lesson plays it sentence by sentence."
        }
    }

    private var submitLabel: LocalizedStringKey {
        source == .text ? "Create" : "Import"
    }

    private var canSubmit: Bool {
        switch source {
        case .text: !title.trimmingCharacters(in: .whitespaces).isEmpty && !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        case .article, .youtube: !url.trimmingCharacters(in: .whitespaces).isEmpty
        case .audio: !title.trimmingCharacters(in: .whitespaces).isEmpty && audioFile != nil
        }
    }

    @ViewBuilder private func fieldError(_ field: String) -> some View {
        if let message = fieldErrors[field]?.first {
            Text(message)
                .font(.footnote)
                .foregroundStyle(.red)
        }
    }

    // MARK: On-device transcription (Voz)

    private var canTranscribeOnDevice: Bool { OnDevice.canTranscribe(language) }

    @ViewBuilder private var transcriptionSection: some View {
        Section {
            Toggle("Transcribe on this device", isOn: $transcribeOnDevice)
                .disabled(submitting || !canTranscribeOnDevice)
                .accessibilityIdentifier("import-transcribe-on-device")
            if let phase {
                VStack(alignment: .leading, spacing: 6) {
                    switch phase {
                    case .downloading(let fraction):
                        Text("Downloading the speech model…")
                        ProgressView(value: fraction)
                    case .transcribing(let fraction):
                        Text("Transcribing on this device…")
                        ProgressView(value: fraction)
                    case .uploading:
                        Text("Uploading…")
                        ProgressView()
                    }
                }
                .font(.subheadline)
                .foregroundStyle(.secondary)
            }
        } footer: {
            if !canTranscribeOnDevice {
                Text("The speech model doesn't know this language yet, so the server transcribes the recording.")
            } else if transcribeOnDevice && !OnDevice.isVozDownloaded {
                Text("Private and fast, with Voz by Desert Ant Labs. The first time, the app downloads the speech model (337 MB).")
            } else if transcribeOnDevice {
                Text("Private and fast, with Voz by Desert Ant Labs. The lesson is ready as soon as it's uploaded.")
            } else {
                Text("The server transcribes the recording, which takes a few minutes.")
            }
        }
    }

    private func pickAudio(_ picked: URL) {
        fieldErrors["audio"] = nil
        let accessing = picked.startAccessingSecurityScopedResource()
        defer { if accessing { picked.stopAccessingSecurityScopedResource() } }
        do {
            let folder = FileManager.default.temporaryDirectory.appending(path: "imports/\(UUID().uuidString)")
            try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
            let copy = folder.appending(path: picked.lastPathComponent)
            try FileManager.default.copyItem(at: picked, to: copy)
            let size = (try? copy.resourceValues(forKeys: [.fileSizeKey]).fileSize) ?? 0
            guard size <= Self.maxAudioBytes else {
                fieldErrors["audio"] = [String(localized: "Choose a recording of 100 MB or less.")]
                return
            }
            audioFile = copy
            if title.trimmingCharacters(in: .whitespaces).isEmpty {
                title = picked.deletingPathExtension().lastPathComponent
            }
        } catch {
            self.error = error.localizedDescription
        }
    }

    /// Transcribes the recording with Voz, or returns nil to let the server do it.
    private func transcribe(_ file: URL) async -> String? {
        guard session.instance.runsOnDeviceModels, transcribeOnDevice, canTranscribeOnDevice else { return nil }
        OnDevice.configure(session.instance)
        let (updates, continuation) = AsyncStream.makeStream(of: Transcriber.Phase.self, bufferingPolicy: .bufferingNewest(1))
        let watcher = Task { @MainActor in
            for await update in updates {
                switch update {
                case .downloading(let fraction): phase = .downloading(fraction)
                case .transcribing(let fraction): phase = .transcribing(fraction)
                }
            }
        }
        defer {
            continuation.finish()
            watcher.cancel()
        }
        phase = OnDevice.isVozDownloaded ? .transcribing(0) : .downloading(0)
        do {
            let words = try await Transcriber.shared.transcribe(file) { continuation.yield($0) }
            guard !words.isEmpty, let json = try? JSONEncoder().encode(words) else { return nil }
            return String(decoding: json, as: UTF8.self)
        } catch {
            return nil
        }
    }

    private func uploadAudio() async throws -> Lesson {
        guard let file = audioFile else { throw APIError.invalid(message: "", fields: [:]) }
        let transcript = await transcribe(file)
        phase = .uploading
        let data = try await Task.detached { try Data(contentsOf: file) }.value
        var fields = [("title", title.trimmingCharacters(in: .whitespaces)), ("language", language)]
        if let transcript { fields.append(("transcript", transcript)) }
        let mimeType = UTType(filenameExtension: file.pathExtension)?.preferredMIMEType ?? "audio/mpeg"
        return try await session.send(.upload("imports/audio", fields: fields, file: ("audio", file.lastPathComponent, mimeType, data)))
    }

    // MARK: Language detection (Tongue)

    @ViewBuilder private var languageSuggestion: some View {
        if source == .text, let suggestedLanguage, suggestedLanguage != language,
           let suggested = session.instance.language(suggestedLanguage) {
            HStack {
                Label {
                    Text("Looks like \(suggested.localizedName)")
                } icon: {
                    Image(systemName: "sparkles")
                }
                .font(.subheadline)
                .foregroundStyle(.secondary)
                Spacer()
                Button("Use it") { language = suggested.code }
                    .buttonStyle(.borderless)
                    .accessibilityIdentifier("import-use-detected-language")
            }
        }
    }

    private func suggestLanguage() async {
        guard session.instance.runsOnDeviceModels, detectLanguage else {
            suggestedLanguage = nil
            return
        }
        try? await Task.sleep(for: .milliseconds(400))
        guard !Task.isCancelled else { return }
        OnDevice.configure(session.instance)
        let text = text
        suggestedLanguage = await Task.detached { OnDevice.detectLanguage(text) }.value
    }

    // MARK: Submitting

    private func submit() {
        struct TextBody: Encodable { let title, language, text: String }
        struct LinkBody: Encodable { let url, language: String }

        let endpoint: Endpoint? = switch source {
        case .text: .send("POST", "lessons", TextBody(title: title.trimmingCharacters(in: .whitespaces), language: language, text: text))
        case .article: .send("POST", "imports/articles", LinkBody(url: url.trimmingCharacters(in: .whitespaces), language: language))
        case .youtube: .send("POST", "imports/videos", LinkBody(url: url.trimmingCharacters(in: .whitespaces), language: language))
        case .audio: nil
        }
        submitting = true
        fieldErrors = [:]
        Task {
            defer {
                submitting = false
                phase = nil
            }
            do {
                let lesson: Lesson = if let endpoint { try await session.send(endpoint) } else { try await uploadAudio() }
                Haptics.success()
                dismiss()
                onCreate(lesson)
            } catch {
                if case .invalid(_, let fields) = APIError.from(error), !fields.isEmpty {
                    fieldErrors = fields
                } else {
                    self.error = error.localizedDescription
                }
            }
        }
    }
}
