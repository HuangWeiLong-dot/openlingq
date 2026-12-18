import SwiftUI

struct SettingsView: View {
    @Environment(AppModel.self) private var app
    @Environment(Session.self) private var session
    @State private var web: IdentifiedURL?
    @State private var confirmingSignOut = false
    @AppStorage(OnDevice.transcribeKey) private var transcribeOnDevice = true
    @AppStorage(OnDevice.detectLanguageKey) private var detectLanguage = true
    @AppStorage(Speaker.naturalVoicesKey) private var naturalVoices = true
    @State private var study: StudyStats?

    private static let sourceCode = URL(string: "https://github.com/alexisbcz/openlingq")!

    var body: some View {
        NavigationStack {
            Form {
                Section("Account") {
                    LabeledContent("Name", value: session.user.name)
                    LabeledContent("Email", value: session.user.email)
                }

                Section {
                    NavigationLink {
                        LanguagePickerView()
                    } label: {
                        LabeledContent("I'm learning", value: session.language?.localizedName ?? "–")
                    }
                }

                Section {
                    DailyGoalPicker(goal: study?.dailyGoal ?? 20) { stats in
                        if let stats { study = stats }
                    }
                } header: {
                    Text("Guided courses")
                }

                Section {
                    LabeledContent("Address", value: session.server.absoluteString)
                    LabeledContent("Status") {
                        HStack(spacing: 6) {
                            Image(systemName: session.isOffline ? "wifi.slash" : "checkmark.circle.fill")
                            session.isOffline ? Text("Offline") : Text("Connected")
                        }
                        .foregroundStyle(session.isOffline ? Color.orange : Color.knownSwatch)
                    }
                    if session.pendingWrites > 0 {
                        LabeledContent("Waiting to sync", value: "\(session.pendingWrites)")
                        Button("Sync now") { Task { await session.flush() } }
                    }
                } header: {
                    Text("Server")
                } footer: {
                    Text("Changes made offline are kept on this device and sent in order when the server is back.")
                }

                if session.instance.runsOnDeviceModels {
                    Section {
                        Toggle("Transcribe recordings on this device", isOn: $transcribeOnDevice)
                        Toggle("Detect a text's language", isOn: $detectLanguage)
                    } header: {
                        Text("On-device AI")
                    } footer: {
                        Text("Desert Ant Labs' models run on your iPhone, so recordings and texts stay private. The speech model is downloaded the first time you use it (337 MB).")
                    }
                }

                if !session.instance.phononModels.isEmpty {
                    Section {
                        Toggle("Natural voices", isOn: $naturalVoices)
                            .accessibilityIdentifier("natural-voices")
                    } footer: {
                        Text("Gradium's Phonon reads guided courses and the reader's words aloud on your iPhone. Each language's voice is downloaded the first time it's needed; until then, the system's voices read aloud.")
                    }
                }

                Section("About") {
                    Button {
                        web = IdentifiedURL(url: session.server.appending(path: "docs"))
                    } label: {
                        Label("Documentation", systemImage: "book")
                    }
                    Link(destination: Self.sourceCode) {
                        Label("Source code", systemImage: "chevron.left.forwardslash.chevron.right")
                    }
                    LabeledContent("Version", value: Self.version)
                }

                Section {
                    Button("Sign out", role: .destructive) { confirmingSignOut = true }
                        .frame(maxWidth: .infinity)
                }
            }
            .navigationTitle("Settings")
            .task { await loadStudy() }
            .sheet(item: $web) { SafariView(url: $0.url).ignoresSafeArea() }
            .confirmationDialog("Sign out of this server?", isPresented: $confirmingSignOut, titleVisibility: .visible) {
                Button("Sign out", role: .destructive) { Task { await app.signOut() } }
            } message: {
                if session.pendingWrites > 0 {
                    Text("\(session.pendingWrites) changes haven't synced yet and will be lost.")
                }
            }
        }
    }

    private func loadStudy() async {
        if study == nil { study = session.cache.load("guided-stats") }
        if let fresh: StudyStats = try? await session.fetch(.get("guided/stats"), cacheKey: "guided-stats") { study = fresh }
    }

    private static var version: String {
        let info = Bundle.main.infoDictionary
        let version = info?["CFBundleShortVersionString"] as? String ?? "1.0"
        let build = info?["CFBundleVersion"] as? String ?? "1"
        return "\(version) (\(build))"
    }
}
