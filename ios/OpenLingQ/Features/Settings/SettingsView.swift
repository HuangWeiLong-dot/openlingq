import SwiftUI

struct SettingsView: View {
    @Environment(AppModel.self) private var app
    @Environment(Session.self) private var session
    @State private var web: IdentifiedURL?
    @State private var confirmingSignOut = false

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

    private static var version: String {
        let info = Bundle.main.infoDictionary
        let version = info?["CFBundleShortVersionString"] as? String ?? "1.0"
        let build = info?["CFBundleVersion"] as? String ?? "1"
        return "\(version) (\(build))"
    }
}
