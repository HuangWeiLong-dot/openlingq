import Foundation
import Observation
import UIKit

/// Whether someone is signed in, and to which server.
@MainActor @Observable
final class AppModel {
    private(set) var session: Session?
    /// The server chosen on the first screen, kept to prefill it.
    var lastServer: URL? { UserDefaults.standard.url(forKey: Keys.server) }

    let connectivity = Connectivity()

    private enum Keys {
        static let server = "server"
        static let instance = "instance"
        static let user = "user"
    }

    init() {
        #if DEBUG
        if DebugLaunch.reset { Self.forget() }
        #endif
        restore()
        connectivity.onReconnect = { [weak self] in
            Task { await self?.becameActive() }
        }
    }

    private func restore() {
        guard let server = lastServer,
              let token = Keychain.token(for: server),
              let instance: Instance = Self.load(Keys.instance),
              let user: User = Self.load(Keys.user)
        else { return }
        start(Session(server: server, token: token, instance: instance, user: user))
    }

    func signIn(server: URL, instance: Instance, email: String, password: String) async throws(APIError) {
        let client = APIClient(server: server)
        let signedIn = try await client.signIn(email: email, password: password, deviceName: UIDevice.current.name)
        finishSignIn(server: server, instance: instance, signedIn: signedIn)
    }

    /// Trades the code from Sign in with Google's browser session for a token.
    func signInWithGoogle(server: URL, instance: Instance, code: String, verifier: String) async throws(APIError) {
        let signedIn = try await APIClient(server: server).signInWithGoogle(code: code, verifier: verifier)
        finishSignIn(server: server, instance: instance, signedIn: signedIn)
    }

    private func finishSignIn(server: URL, instance: Instance, signedIn: SignedIn) {
        UserDefaults.standard.set(server, forKey: Keys.server)
        Keychain.setToken(signedIn.token, for: server)
        Self.saveInstance(instance)
        Self.saveUser(signedIn.user)
        start(Session(server: server, token: signedIn.token, instance: instance, user: signedIn.user))
    }

    func signOut() async {
        guard let session else { return }
        try? await session.client.data(.delete("sessions/current"))
        end(session)
    }

    /// Called when the app comes to the foreground.
    func becameActive() async {
        guard let session else { return }
        await session.flush()
        await session.refreshProfile()
    }

    private func start(_ session: Session) {
        session.onUnauthenticated = { [weak self, weak session] in
            guard let self, let session, self.session === session else { return }
            self.end(session)
        }
        self.session = session
        Task {
            await session.loadPendingCount()
            await session.flush()
            await session.refreshProfile()
            await session.refreshInstance()
        }
    }

    private func end(_ session: Session) {
        Keychain.setToken(nil, for: session.server)
        UserDefaults.standard.removeObject(forKey: Keys.user)
        try? FileManager.default.removeItem(at: DiskCache.accountDirectory(server: session.server, user: session.user.id))
        self.session = nil
    }

    static func saveUser(_ user: User) { save(user, Keys.user) }
    static func saveInstance(_ instance: Instance) { save(instance, Keys.instance) }

    private static func save(_ value: some Encodable, _ key: String) {
        UserDefaults.standard.set(try? JSON.encoder.encode(value), forKey: key)
    }

    private static func load<T: Decodable>(_ key: String) -> T? {
        UserDefaults.standard.data(forKey: key).flatMap { try? JSON.decoder.decode(T.self, from: $0) }
    }

    private static func forget() {
        if let server = UserDefaults.standard.url(forKey: Keys.server) { Keychain.setToken(nil, for: server) }
        for key in [Keys.server, Keys.instance, Keys.user] { UserDefaults.standard.removeObject(forKey: key) }
    }
}
