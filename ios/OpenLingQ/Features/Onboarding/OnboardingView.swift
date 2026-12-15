import SwiftUI
import UIKit

/// The server address, then email and password.
struct OnboardingView: View {
    @Environment(AppModel.self) private var app
    @State private var address = ""
    @State private var checking = false
    @State private var error: String?
    @State private var found: URL?
    @FocusState private var focused: Bool
    @State private var instances: [URL: Instance] = [:]

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    VStack(spacing: 14) {
                        Image("Logo")
                            .resizable()
                            .scaledToFit()
                            .frame(width: 84, height: 84)
                            .clipShape(RoundedRectangle(cornerRadius: 20, style: .continuous))
                            .accessibilityHidden(true)
                        Text("OpenLingQ")
                            .font(.largeTitle.bold())
                        Text("Learn languages by reading what you love.")
                            .font(.callout)
                            .foregroundStyle(.secondary)
                            .multilineTextAlignment(.center)
                    }
                    .frame(maxWidth: .infinity)
                    .listRowBackground(Color.clear)
                }

                Section {
                    TextField("https://openlingq.example.com", text: $address)
                        .textContentType(.URL)
                        .keyboardType(.URL)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                        .submitLabel(.continue)
                        .focused($focused)
                        .onSubmit(check)
                        .accessibilityIdentifier("server-address")
                } header: {
                    Text("Server")
                } footer: {
                    Text("The address of your OpenLingQ server, cloud or self-hosted. On your own network, something like 192.168.1.20:8000 works too.")
                }

                if let error {
                    Section {
                        Label(error, systemImage: "exclamationmark.triangle")
                            .foregroundStyle(.red)
                    }
                }

                Section {
                    Button(action: check) {
                        Group {
                            if checking { ProgressView().tint(Color.onBrand) } else { Text("Continue").fontWeight(.semibold) }
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 6)
                    }
                    .brandProminent()
                    .listRowInsets(EdgeInsets())
                    .listRowBackground(Color.clear)
                    .disabled(address.trimmingCharacters(in: .whitespaces).isEmpty || checking)
                    .accessibilityIdentifier("server-continue")
                }
            }
            .navigationTitle("Welcome")
            .navigationBarTitleDisplayMode(.inline)
            .navigationDestination(item: $found) { server in
                if let instance = instances[server] {
                    SignInView(server: server, instance: instance)
                }
            }
            .onAppear {
                if address.isEmpty, let last = app.lastServer { address = last.absoluteString }
            }
        }
    }

    private func check() {
        guard let url = ServerAddress.normalize(address) else {
            error = String(localized: "That doesn't look like a web address.")
            focused = false
            return
        }
        checking = true
        error = nil
        Task {
            defer { checking = false }
            do {
                let instance = try await APIClient(server: url).instance()
                instances[url] = instance
                address = url.absoluteString
                found = url
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

struct SignInView: View {
    let server: URL
    let instance: Instance

    @Environment(AppModel.self) private var app
    @State private var email = ""
    @State private var password = ""
    @State private var signingIn = false
    @State private var googling = false
    @State private var browser = GoogleBrowserSession()
    @State private var error: String?
    @State private var web: IdentifiedURL?
    @FocusState private var field: Field?

    private enum Field { case email, password }

    var body: some View {
        Form {
            if instance.offersGoogle {
                Section {
                    Button(action: signInWithGoogle) {
                        HStack(spacing: 10) {
                            if googling {
                                ProgressView()
                            } else {
                                Image("GoogleG")
                                    .renderingMode(.original)
                                    .resizable()
                                    .scaledToFit()
                                    .frame(width: 18, height: 18)
                                    .accessibilityHidden(true)
                            }
                            Text("Continue with Google").fontWeight(.semibold)
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 6)
                    }
                    // Neutral, like the form's rows: the brand colour is for the password sign-in.
                    .buttonStyle(.borderedProminent)
                    .tint(Color(.secondarySystemGroupedBackground))
                    .foregroundStyle(.primary)
                    .listRowInsets(EdgeInsets())
                    .listRowBackground(Color.clear)
                    .disabled(signingIn || googling)
                    .accessibilityIdentifier("google")
                } header: {
                    Text("Welcome back")
                } footer: {
                    OrDivider().padding(.top, 18)
                }
            }

            Section {
                TextField("you@example.com", text: $email)
                    .textContentType(.username)
                    .keyboardType(.emailAddress)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .focused($field, equals: .email)
                    .submitLabel(.next)
                    .onSubmit { field = .password }
                    .accessibilityIdentifier("email")
                SecureField("Password", text: $password)
                    .textContentType(.password)
                    .focused($field, equals: .password)
                    .submitLabel(.go)
                    .onSubmit(signIn)
                    .accessibilityIdentifier("password")
            } header: {
                if !instance.offersGoogle { Text("Welcome back") }
            } footer: {
                Text(server.host() ?? server.absoluteString)
            }

            if let error {
                Section {
                    Label(error, systemImage: "exclamationmark.triangle")
                        .foregroundStyle(.red)
                }
            }

            Section {
                Button(action: signIn) {
                    Group {
                        if signingIn { ProgressView().tint(Color.onBrand) } else { Text("Sign in").fontWeight(.semibold) }
                    }
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 6)
                }
                .brandProminent()
                .listRowInsets(EdgeInsets())
                .listRowBackground(Color.clear)
                .disabled(email.isEmpty || password.isEmpty || signingIn || googling)
                .accessibilityIdentifier("sign-in")
            }

            if instance.registration {
                Section {
                    Button("Create an account") {
                        web = IdentifiedURL(url: server.appending(path: "register"))
                    }
                } footer: {
                    Text("Accounts are created on the website. Come back here to sign in.")
                }
            }
        }
        .navigationTitle("Sign in")
        .onAppear { field = .email }
        .sheet(item: $web) { SafariView(url: $0.url).ignoresSafeArea() }
    }

    private func signIn() {
        guard !email.isEmpty, !password.isEmpty else { return }
        field = nil
        signingIn = true
        error = nil
        Task {
            defer { signingIn = false }
            do {
                try await app.signIn(server: server, instance: instance, email: email, password: password)
            } catch {
                self.error = error.localizedDescription
            }
        }
    }

    /// Opens Google in a browser session, then trades the code it brings back for a token.
    private func signInWithGoogle() {
        field = nil
        googling = true
        error = nil
        let verifier = PKCE.verifier()
        let url = APIClient(server: server).googleRedirectURL(challenge: PKCE.challenge(for: verifier), deviceName: UIDevice.current.name)
        Task {
            defer { googling = false }
            do {
                guard let callback = try await browser.start(url) else { return }
                switch GoogleCallback(url: callback) {
                case .code(let code):
                    try await app.signInWithGoogle(server: server, instance: instance, code: code, verifier: verifier)
                case .failed(let message):
                    error = message
                case .cancelled:
                    break
                case nil:
                    error = String(localized: "Sign in with Google didn't finish. Please try again.")
                }
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

/// A line, "or", a line: between Sign in with Google and the password form.
private struct OrDivider: View {
    var body: some View {
        HStack(spacing: 12) {
            line
            Text("or")
                .font(.footnote)
                .foregroundStyle(.secondary)
            line
        }
        .frame(maxWidth: .infinity)
    }

    private var line: some View {
        Rectangle()
            .fill(.separator)
            .frame(height: 1)
    }
}
