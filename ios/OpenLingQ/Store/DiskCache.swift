import Foundation

/// The last copy of every list and lesson the app fetched, as JSON files in
/// Application Support, so the app works offline. One folder per account.
struct DiskCache: Sendable {
    let directory: URL

    init(directory: URL) {
        self.directory = directory
        try? FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
    }

    static func forAccount(server: URL, user: Int) -> DiskCache {
        DiskCache(directory: accountDirectory(server: server, user: user).appending(path: "cache"))
    }

    static func accountDirectory(server: URL, user: Int) -> URL {
        let name = (server.host() ?? "server") + "-\(server.port ?? 0)-\(user)"
        return URL.applicationSupportDirectory.appending(path: "Accounts").appending(path: name)
    }

    func load<T: Decodable>(_ key: String, as type: T.Type = T.self) -> T? {
        guard let data = try? Data(contentsOf: file(key)) else { return nil }
        return try? JSON.decoder.decode(T.self, from: data)
    }

    func save(_ value: some Encodable, _ key: String) {
        guard let data = try? JSON.encoder.encode(value) else { return }
        try? data.write(to: file(key), options: .atomic)
    }

    func remove(_ key: String) {
        try? FileManager.default.removeItem(at: file(key))
    }

    private func file(_ key: String) -> URL {
        let safe = key.map { $0.isLetter || $0.isNumber || $0 == "-" ? $0 : "_" }
        return directory.appending(path: String(safe) + ".json")
    }
}
