import Foundation
import Testing
@testable import OpenLingQ

struct PKCETests {
    // RFC 7636, appendix B: the verifier's 32 octets, the verifier, and its S256 challenge.
    @Test func matchesTheRFCTestVector() {
        let octets: [UInt8] = [116, 24, 223, 180, 151, 153, 224, 37, 79, 250, 96, 125, 216, 173, 187, 186,
                               22, 212, 37, 77, 105, 214, 191, 240, 91, 88, 5, 88, 83, 132, 141, 121]
        #expect(PKCE.base64URL(Data(octets)) == "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk")
        #expect(PKCE.challenge(for: "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk") == "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM")
    }

    @Test func verifiersAreUnpaddedBase64URLOf32Bytes() {
        let verifier = PKCE.verifier()
        #expect(verifier.count == 43)
        #expect(verifier.allSatisfy { $0.isASCII && ($0.isLetter || $0.isNumber || $0 == "-" || $0 == "_") })
        #expect(PKCE.verifier() != verifier)
    }

    @Test func base64URLHasNoPlusSlashOrPadding() {
        #expect(PKCE.base64URL(Data([0xfb, 0xff, 0xfe])) == "-__-")
        #expect(PKCE.base64URL(Data([0xff])) == "_w")
    }
}

struct GoogleCallbackTests {
    @Test func readsTheCode() {
        #expect(GoogleCallback(url: URL(string: "openlingq://auth?code=abc123")!) == .code("abc123"))
    }

    @Test func readsTheError() {
        #expect(GoogleCallback(url: URL(string: "openlingq://auth?error=This%20Google%20account%20is%20not%20verified.")!)
            == .failed("This Google account is not verified."))
    }

    @Test func anEmptyErrorMeansCancelled() {
        #expect(GoogleCallback(url: URL(string: "openlingq://auth?error=")!) == .cancelled)
        #expect(GoogleCallback(url: URL(string: "openlingq://auth?error")!) == .cancelled)
    }

    @Test func ignoresOtherURLs() {
        #expect(GoogleCallback(url: URL(string: "openlingq://auth")!) == nil)
        #expect(GoogleCallback(url: URL(string: "openlingq://other?code=abc")!) == nil)
        #expect(GoogleCallback(url: URL(string: "https://auth?code=abc")!) == nil)
    }

    @Test func buildsTheRedirectURL() throws {
        let client = APIClient(server: URL(string: "https://openlingq.example.com")!)
        let url = client.googleRedirectURL(challenge: "E9Melhoa2OwvFrEXGM-cMwtCDaI1c44ePxBMFPOcwJM", deviceName: "Ada's iPhone")
        let components = try #require(URLComponents(url: url, resolvingAgainstBaseURL: false))
        #expect(components.host == "openlingq.example.com")
        #expect(components.path == "/auth/google/redirect")
        let query = Dictionary(uniqueKeysWithValues: (components.queryItems ?? []).map { ($0.name, $0.value ?? "") })
        #expect(query == ["app": "1", "challenge": "E9Melhoa2OwvFrEXGM-cMwtCDaI1c44ePxBMFPOcwJM", "device_name": "Ada's iPhone"])
    }
}

/// Answers POST /api/v1/sessions/social like the server: 201 for the code
/// "good" with the verifier "secret", 422 for anything else.
private final class SocialStub: URLProtocol {
    override class func canInit(with request: URLRequest) -> Bool { true }
    override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }
    override func stopLoading() {}

    override func startLoading() {
        struct Body: Decodable { let code, verifier: String }
        let body = (request.httpBody ?? request.httpBodyStream.map(Self.read)).flatMap { try? JSONDecoder().decode(Body.self, from: $0) }
        let ok = request.httpMethod == "POST" && request.url?.path == "/api/v1/sessions/social"
            && body?.code == "good" && body?.verifier == "secret"
        let json = ok
            ? #"{"token":"olq_google","user":{"id":7,"name":"Ada","email":"ada@example.com","email_verified_at":null,"provider":"google","study_language":null,"created_at":"2026-12-15T11:00:26.871066Z","updated_at":"2026-12-15T11:00:26.871066Z"}}"#
            : #"{"message":"This sign-in link has expired. Please try again.","errors":{"code":["This sign-in link has expired. Please try again."]}}"#
        let response = HTTPURLResponse(url: request.url!, statusCode: ok ? 201 : 422, httpVersion: nil, headerFields: ["Content-Type": "application/json"])!
        client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
        client?.urlProtocol(self, didLoad: Data(json.utf8))
        client?.urlProtocolDidFinishLoading(self)
    }

    private static func read(_ stream: InputStream) -> Data {
        stream.open()
        defer { stream.close() }
        var data = Data()
        var buffer = [UInt8](repeating: 0, count: 4096)
        while stream.hasBytesAvailable {
            let count = stream.read(&buffer, maxLength: buffer.count)
            if count <= 0 { break }
            data.append(buffer, count: count)
        }
        return data
    }
}

struct SocialSignInTests {
    private var client: APIClient {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.protocolClasses = [SocialStub.self]
        return APIClient(server: URL(string: "https://openlingq.example.com")!, session: URLSession(configuration: configuration))
    }

    @Test func tradesTheCodeForAToken() async throws {
        let signedIn = try await client.signInWithGoogle(code: "good", verifier: "secret")
        #expect(signedIn.token == "olq_google")
        #expect(signedIn.user.name == "Ada")
    }

    @Test func showsTheServersMessageForABogusCode() async {
        do {
            _ = try await client.signInWithGoogle(code: "bogus", verifier: "secret")
            Issue.record("Expected a 422")
        } catch {
            #expect(error.errorDescription == "This sign-in link has expired. Please try again.")
        }
    }
}
