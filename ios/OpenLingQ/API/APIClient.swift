import Foundation

enum APIError: LocalizedError, Equatable {
    /// The server can't be reached: no network, or the server is down.
    case offline
    /// The token is missing or was revoked.
    case unauthenticated
    case invalid(message: String, fields: [String: [String]])
    case server(status: Int, message: String?)
    case notOpenLingQ
    case decoding(String)

    var errorDescription: String? {
        switch self {
        case .offline: String(localized: "You're offline. Check your connection and try again.")
        case .unauthenticated: String(localized: "Your session has ended. Please sign in again.")
        case .invalid(let message, let fields): fields.values.first?.first ?? message
        case .server(let status, let message): message ?? String(localized: "The server answered with an error (\(status)).")
        case .notOpenLingQ: String(localized: "This address doesn't look like an OpenLingQ server.")
        case .decoding: String(localized: "The server sent something the app doesn't understand. Is it up to date?")
        }
    }

    /// Whether a failed write should wait in the offline queue and be tried again.
    var isRetryable: Bool {
        switch self {
        case .offline: true
        case .server(let status, _): status >= 500 || status == 429 || status == 408
        default: false
        }
    }

    static func from(_ error: Error) -> APIError {
        if let error = error as? APIError { return error }
        if let error = error as? URLError {
            switch error.code {
            case .notConnectedToInternet, .networkConnectionLost, .cannotConnectToHost, .cannotFindHost,
                 .timedOut, .dnsLookupFailed, .internationalRoamingOff, .dataNotAllowed, .secureConnectionFailed:
                return .offline
            default:
                return .server(status: 0, message: error.localizedDescription)
            }
        }
        if error is DecodingError { return .decoding(String(describing: error)) }
        return .server(status: 0, message: error.localizedDescription)
    }
}

/// A request to the API, relative to `<server>/api/v1`.
struct Endpoint: Sendable {
    var method: String
    var path: String
    var query: [URLQueryItem] = []
    var body: Data?
    /// The body's type, when it isn't JSON.
    var contentType: String?
    /// Seconds to wait, when longer than usual (uploads).
    var timeout: TimeInterval?

    static func get(_ path: String, query: [String: String?] = [:]) -> Endpoint {
        Endpoint(
            method: "GET",
            path: path,
            query: query.compactMap { key, value in value.map { URLQueryItem(name: key, value: $0) } }.sorted { $0.name < $1.name }
        )
    }

    static func send(_ method: String, _ path: String, _ body: some Encodable) -> Endpoint {
        Endpoint(method: method, path: path, body: try? JSON.encoder.encode(body))
    }

    static func delete(_ path: String) -> Endpoint {
        Endpoint(method: "DELETE", path: path)
    }

    /// A file upload: text fields and one file, as multipart/form-data.
    static func upload(_ path: String, fields: [(String, String)], file: (field: String, name: String, mimeType: String, data: Data)) -> Endpoint {
        let boundary = "OpenLingQ-\(UUID().uuidString)"
        var body = Data()
        func append(_ text: String) { body.append(Data(text.utf8)) }
        for (name, value) in fields {
            append("--\(boundary)\r\nContent-Disposition: form-data; name=\"\(name)\"\r\n\r\n\(value)\r\n")
        }
        let filename = file.name.replacingOccurrences(of: "\"", with: "")
        append("--\(boundary)\r\nContent-Disposition: form-data; name=\"\(file.field)\"; filename=\"\(filename)\"\r\nContent-Type: \(file.mimeType)\r\n\r\n")
        body.append(file.data)
        append("\r\n--\(boundary)--\r\n")
        return Endpoint(method: "POST", path: path, body: body, contentType: "multipart/form-data; boundary=\(boundary)", timeout: 600)
    }
}

/// Talks to one OpenLingQ server.
struct APIClient: Sendable {
    let server: URL
    var token: String?
    var session: URLSession = .shared

    var apiBase: URL { server.appending(path: "api/v1") }

    /// The app's own language, so validation errors come back in it.
    static var acceptLanguage: String {
        let preferred = Bundle.main.preferredLocalizations.first ?? "en"
        return ["en", "fr", "es"].contains(preferred) ? preferred : "en"
    }

    func request(_ endpoint: Endpoint) -> URLRequest {
        var components = URLComponents(url: apiBase.appending(path: endpoint.path), resolvingAgainstBaseURL: false)!
        if !endpoint.query.isEmpty { components.queryItems = endpoint.query }
        var request = URLRequest(url: components.url!, timeoutInterval: endpoint.timeout ?? 20)
        request.httpMethod = endpoint.method
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        request.setValue(Self.acceptLanguage, forHTTPHeaderField: "Accept-Language")
        if let token { request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization") }
        if let body = endpoint.body {
            request.httpBody = body
            request.setValue(endpoint.contentType ?? "application/json", forHTTPHeaderField: "Content-Type")
        }
        return request
    }

    @discardableResult
    func data(_ endpoint: Endpoint) async throws(APIError) -> Data {
        let data: Data
        let response: URLResponse
        do {
            (data, response) = try await session.data(for: request(endpoint))
        } catch {
            throw APIError.from(error)
        }
        let status = (response as? HTTPURLResponse)?.statusCode ?? 0
        switch status {
        case 200..<300:
            return data
        case 401:
            throw .unauthenticated
        case 422:
            let body = try? JSON.decoder.decode(ErrorBody.self, from: data)
            throw .invalid(message: body?.message ?? "", fields: body?.errors ?? [:])
        default:
            let body = try? JSON.decoder.decode(ErrorBody.self, from: data)
            throw .server(status: status, message: body?.message)
        }
    }

    func send<T: Decodable>(_ endpoint: Endpoint, as type: T.Type = T.self) async throws(APIError) -> T {
        let data = try await data(endpoint)
        do {
            return try JSON.decoder.decode(T.self, from: data)
        } catch {
            throw .decoding(String(describing: error))
        }
    }

    private struct ErrorBody: Decodable {
        let message: String?
        let errors: [String: [String]]?
    }
}

extension APIClient {
    func instance() async throws(APIError) -> Instance {
        let instance: Instance
        do {
            instance = try await send(.get("instance"))
        } catch {
            switch error {
            case .decoding, .server(status: 404, message: _), .server(status: 405, message: _): throw .notOpenLingQ
            default: throw error
            }
        }
        guard instance.name == "OpenLingQ" else { throw .notOpenLingQ }
        return instance
    }

    func signIn(email: String, password: String, deviceName: String) async throws(APIError) -> SignedIn {
        struct Body: Encodable { let email, password, deviceName: String }
        return try await send(.send("POST", "sessions", Body(email: email, password: password, deviceName: deviceName)))
    }

    func audioURL(lesson: Int) -> URL {
        apiBase.appending(path: "lessons/\(lesson)/audio")
    }
}
