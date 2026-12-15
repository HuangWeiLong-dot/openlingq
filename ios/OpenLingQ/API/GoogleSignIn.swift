import AuthenticationServices
import CryptoKit
import Foundation
import UIKit

/// PKCE (RFC 7636, S256): the app keeps the verifier and sends the server its
/// challenge, so a sign-in code is useless to anyone who intercepts it.
enum PKCE {
    /// 32 random bytes, base64url without padding: 43 characters.
    static func verifier() -> String {
        var bytes = [UInt8](repeating: 0, count: 32)
        let status = SecRandomCopyBytes(kSecRandomDefault, bytes.count, &bytes)
        precondition(status == errSecSuccess, "No secure random bytes")
        return base64URL(Data(bytes))
    }

    static func challenge(for verifier: String) -> String {
        base64URL(Data(SHA256.hash(data: Data(verifier.utf8))))
    }

    static func base64URL(_ data: Data) -> String {
        data.base64EncodedString()
            .replacingOccurrences(of: "+", with: "-")
            .replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
    }
}

/// How the browser comes back: `openlingq://auth?code=…` or `openlingq://auth?error=…`.
enum GoogleCallback: Equatable {
    case code(String)
    /// A message from the server to show.
    case failed(String)
    /// The person cancelled on Google (an empty `error`).
    case cancelled

    static let scheme = "openlingq"

    init?(url: URL) {
        guard url.scheme?.lowercased() == Self.scheme, url.host() == "auth",
              let items = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems
        else { return nil }
        if let code = items.first(where: { $0.name == "code" })?.value, !code.isEmpty {
            self = .code(code)
        } else if let error = items.first(where: { $0.name == "error" }) {
            let message = error.value?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
            self = message.isEmpty ? .cancelled : .failed(message)
        } else {
            return nil
        }
    }
}

extension APIClient {
    /// The page that starts Sign in with Google for the app.
    func googleRedirectURL(challenge: String, deviceName: String) -> URL {
        server.appending(path: "auth/google/redirect").appending(queryItems: [
            URLQueryItem(name: "app", value: "1"),
            URLQueryItem(name: "challenge", value: challenge),
            URLQueryItem(name: "device_name", value: deviceName),
        ])
    }

    /// Trades the code from `openlingq://auth` for a token.
    func signInWithGoogle(code: String, verifier: String) async throws(APIError) -> SignedIn {
        struct Body: Encodable { let code, verifier: String }
        return try await send(.send("POST", "sessions/social", Body(code: code, verifier: verifier)))
    }
}

/// Runs the browser part of Sign in with Google in an ASWebAuthenticationSession.
@MainActor
final class GoogleBrowserSession: NSObject, ASWebAuthenticationPresentationContextProviding {
    private var session: ASWebAuthenticationSession?

    /// The callback URL, or nil when the person closed the browser sheet.
    func start(_ url: URL) async throws -> URL? {
        defer { session = nil }
        return try await withCheckedThrowingContinuation { continuation in
            let session = ASWebAuthenticationSession(url: url, callback: .customScheme(GoogleCallback.scheme)) { url, error in
                if let url {
                    continuation.resume(returning: url)
                } else if let error = error as? ASWebAuthenticationSessionError, error.code == .canceledLogin {
                    continuation.resume(returning: nil)
                } else {
                    continuation.resume(throwing: error ?? APIError.server(status: 0, message: nil))
                }
            }
            // Share cookies with Safari, so Google remembers the account.
            session.prefersEphemeralWebBrowserSession = false
            session.presentationContextProvider = self
            self.session = session
            if !session.start() {
                continuation.resume(throwing: APIError.server(status: 0, message: String(localized: "Couldn't open the sign-in page.")))
            }
        }
    }

    nonisolated func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
        MainActor.assumeIsolated {
            let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            if let window = scenes.flatMap(\.windows).first(where: \.isKeyWindow) { return window }
            return scenes.first.map { UIWindow(windowScene: $0) } ?? UIWindow()
        }
    }
}
