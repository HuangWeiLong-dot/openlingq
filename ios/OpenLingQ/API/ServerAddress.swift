import Foundation

/// Turns what someone types as their server ("localhost:8000",
/// "openlingq.example.com/", "https://lingq.home.arpa/api/v1") into the
/// server's base URL. Local hosts get http, since self-hosters often serve
/// plain http on their network; everything else gets https.
enum ServerAddress {
    static func normalize(_ input: String) -> URL? {
        var text = input.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty, !text.contains(" ") else { return nil }

        if !text.contains("://") {
            text = (isLocal(host(in: text)) ? "http://" : "https://") + text
        }
        guard var components = URLComponents(string: text),
              let scheme = components.scheme?.lowercased(), ["http", "https"].contains(scheme),
              let host = components.host, !host.isEmpty
        else { return nil }

        components.scheme = scheme
        components.host = host.lowercased()
        components.query = nil
        components.fragment = nil
        components.user = nil
        components.password = nil
        var path = components.path
        while path.hasSuffix("/") { path.removeLast() }
        for suffix in ["/api/v1", "/api", "/login"] where path.hasSuffix(suffix) {
            path.removeLast(suffix.count)
        }
        components.path = path
        return components.url
    }

    /// The host part of an address typed without a scheme.
    static func host(in text: String) -> String {
        let authority = text.split(separator: "/", maxSplits: 1).first.map(String.init) ?? text
        if authority.hasPrefix("["), let end = authority.firstIndex(of: "]") {
            return String(authority[authority.index(after: authority.startIndex)..<end])
        }
        return authority.split(separator: ":").first.map(String.init) ?? authority
    }

    static func isLocal(_ host: String) -> Bool {
        let host = host.lowercased()
        if host == "localhost" || host.contains(":") { return true }
        if [".local", ".lan", ".home", ".home.arpa", ".internal", ".localhost"].contains(where: host.hasSuffix) {
            return true
        }
        let parts = host.split(separator: ".", omittingEmptySubsequences: false)
        return parts.count == 4 && parts.allSatisfy { UInt8($0) != nil }
    }
}
