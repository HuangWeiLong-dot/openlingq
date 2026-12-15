import SwiftUI

/// Paste a text, or import an article or a YouTube video.
struct ImportView: View {
    var onCreate: (Lesson) -> Void

    enum Source: String, CaseIterable, Identifiable {
        case text, article, youtube
        var id: Self { self }

        var label: LocalizedStringKey {
            switch self {
            case .text: "Text"
            case .article: "Article"
            case .youtube: "YouTube"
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
                }
            }
            .navigationTitle("Import")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel") { dismiss() }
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
            .errorAlert($error)
        }
        .presentationDragIndicator(.visible)
    }

    private var description: LocalizedStringKey {
        switch source {
        case .text: "Anything you want to read: a song, a story, an email."
        case .article: "We keep the article and drop menus, ads and comments."
        case .youtube: "Its subtitles become the lesson, synced to the video sentence by sentence."
        }
    }

    private var submitLabel: LocalizedStringKey {
        source == .text ? "Create" : "Import"
    }

    private var canSubmit: Bool {
        switch source {
        case .text: !title.trimmingCharacters(in: .whitespaces).isEmpty && !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        case .article, .youtube: !url.trimmingCharacters(in: .whitespaces).isEmpty
        }
    }

    @ViewBuilder private func fieldError(_ field: String) -> some View {
        if let message = fieldErrors[field]?.first {
            Text(message)
                .font(.footnote)
                .foregroundStyle(.red)
        }
    }

    private func submit() {
        struct TextBody: Encodable { let title, language, text: String }
        struct LinkBody: Encodable { let url, language: String }

        let endpoint: Endpoint = switch source {
        case .text: .send("POST", "lessons", TextBody(title: title.trimmingCharacters(in: .whitespaces), language: language, text: text))
        case .article: .send("POST", "imports/articles", LinkBody(url: url.trimmingCharacters(in: .whitespaces), language: language))
        case .youtube: .send("POST", "imports/videos", LinkBody(url: url.trimmingCharacters(in: .whitespaces), language: language))
        }
        submitting = true
        fieldErrors = [:]
        Task {
            defer { submitting = false }
            do {
                let lesson: Lesson = try await session.send(endpoint)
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
