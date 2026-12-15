import Foundation

/// A write the server hasn't seen yet: saving a word, answering a card,
/// finishing a lesson.
struct PendingWrite: Codable, Identifiable, Equatable, Sendable {
    var id = UUID()
    var method: String
    var path: String
    var body: Data?
    var createdAt = Date()

    init(_ endpoint: Endpoint) {
        method = endpoint.method
        path = endpoint.path
        body = endpoint.body
    }

    var endpoint: Endpoint {
        Endpoint(method: method, path: path, body: body)
    }
}

/// Writes made offline, saved to disk and replayed in order once the server
/// is reachable again. Replaying stops at the first write that should be
/// retried, so later writes never overtake earlier ones.
actor OfflineQueue {
    enum Outcome: Sendable {
        /// Sent, or refused for good (a 4xx): either way it's done.
        case done
        /// Still offline or the server is struggling: keep it and stop.
        case retryLater
    }

    typealias Sender = @Sendable (PendingWrite) async -> Outcome

    private let file: URL
    private var writes: [PendingWrite]
    private var flushing = false
    private var sender: Sender?

    init(file: URL, sender: Sender? = nil) {
        self.file = file
        self.sender = sender
        writes = (try? Data(contentsOf: file)).flatMap { try? JSON.decoder.decode([PendingWrite].self, from: $0) } ?? []
    }

    func setSender(_ sender: @escaping Sender) {
        self.sender = sender
    }

    var pending: [PendingWrite] { writes }
    var isEmpty: Bool { writes.isEmpty }

    func enqueue(_ write: PendingWrite) {
        writes.append(write)
        persist()
    }

    /// Sends what's waiting, oldest first. Returns how many are left.
    @discardableResult
    func flush() async -> Int {
        guard let sender, !flushing else { return writes.count }
        flushing = true
        defer { flushing = false }
        while let next = writes.first {
            guard await sender(next) == .done else { break }
            writes.removeAll { $0.id == next.id }
            persist()
        }
        return writes.count
    }

    func clear() {
        writes = []
        persist()
    }

    private func persist() {
        try? FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        if let data = try? JSON.encoder.encode(writes) {
            try? data.write(to: file, options: .atomic)
        }
    }
}
