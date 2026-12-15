import SwiftUI

/// Chooses the language to study, on first sign-in and from Settings.
struct LanguagePickerView: View {
    var isOnboarding = false

    @Environment(Session.self) private var session
    @Environment(\.dismiss) private var dismiss
    @State private var search = ""
    @State private var saving: String?
    @State private var error: String?

    private var languages: [Language] {
        let sorted = session.instance.languages.sorted { $0.localizedName.localizedCompare($1.localizedName) == .orderedAscending }
        guard !search.isEmpty else { return sorted }
        return sorted.filter { $0.localizedName.localizedCaseInsensitiveContains(search) || $0.name.localizedCaseInsensitiveContains(search) }
    }

    var body: some View {
        List {
            if isOnboarding {
                Section {
                    Text("Which language are you learning? You can switch at any time in Settings.")
                        .foregroundStyle(.secondary)
                }
            }
            Section {
                ForEach(languages) { language in
                    Button {
                        choose(language)
                    } label: {
                        HStack {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(language.localizedName)
                                    .foregroundStyle(.primary)
                                Text(Locale(identifier: language.code).localizedString(forLanguageCode: language.code)?.localizedCapitalized ?? language.name)
                                    .font(.footnote)
                                    .foregroundStyle(.secondary)
                            }
                            Spacer()
                            if saving == language.code {
                                ProgressView()
                            } else if session.user.studyLanguage == language.code {
                                Image(systemName: "checkmark")
                                    .foregroundStyle(.tint)
                                    .fontWeight(.semibold)
                            }
                        }
                    }
                    .disabled(saving != nil)
                }
            }
        }
        .navigationTitle("I'm learning")
        .searchable(text: $search, placement: .navigationBarDrawer(displayMode: .automatic))
        .toolbar {
            if isOnboarding {
                ToolbarItem(placement: .topBarLeading) {
                    SignOutButton()
                }
            }
        }
        .errorAlert($error)
        .task { await session.refreshInstance() }
    }

    private func choose(_ language: Language) {
        guard language.code != session.user.studyLanguage else { return dismiss() }
        saving = language.code
        Task {
            defer { saving = nil }
            do {
                try await session.chooseLanguage(language.code)
                Haptics.success()
                if !isOnboarding { dismiss() }
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

struct SignOutButton: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        Button("Sign out") {
            Task { await app.signOut() }
        }
    }
}
