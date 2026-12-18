import Foundation
import Observation

enum AppTab: String, Hashable, CaseIterable, Sendable {
    case home, library, vocabulary, review, settings
}

/// A signed-in account on one server: its API client, offline cache and
/// queue of writes waiting for the network.
@MainActor @Observable
final class Session {
    let server: URL
    let client: APIClient
    let cache: DiskCache
    @ObservationIgnored let queue: OfflineQueue
    @ObservationIgnored var onUnauthenticated: () -> Void = {}

    var instance: Instance
    var user: User
    var due = 0
    var pendingWrites = 0
    /// The last request couldn't reach the server, so screens show cached data.
    var isOffline = false
    var selectedTab: AppTab = .home
    /// Bumped whenever words change, so lists showing them reload.
    var vocabularyRevision = 0

    init(server: URL, token: String, instance: Instance, user: User) {
        self.server = server
        self.instance = instance
        self.user = user
        Speaker.shared.configure(models: instance.phononModels)
        let client = APIClient(server: server, token: token)
        self.client = client
        let account = DiskCache.accountDirectory(server: server, user: user.id)
        cache = DiskCache(directory: account.appending(path: "cache"))
        queue = OfflineQueue(file: account.appending(path: "pending-writes.json")) { write in
            do {
                try await client.data(write.endpoint)
                return .done
            } catch {
                let error = APIError.from(error)
                return error.isRetryable || error == .unauthenticated ? .retryLater : .done
            }
        }
    }

    var language: Language? { instance.language(user.studyLanguage) }

    /// Fetches from the server and caches the answer; offline, falls back to the cache.
    func fetch<T: Codable & Sendable>(_ endpoint: Endpoint, cacheKey: String? = nil) async throws(APIError) -> T {
        do {
            let value: T = try await client.send(endpoint)
            isOffline = false
            if let cacheKey { cache.save(value, cacheKey) }
            return value
        } catch {
            handle(error)
            if error == .offline, let cacheKey, let cached: T = cache.load(cacheKey) {
                return cached
            }
            throw error
        }
    }

    /// Sends a request that changes nothing worth queueing (deletes, imports).
    func send<T: Decodable & Sendable>(_ endpoint: Endpoint) async throws(APIError) -> T {
        do {
            let value: T = try await client.send(endpoint)
            isOffline = false
            return value
        } catch {
            handle(error)
            throw error
        }
    }

    func perform(_ endpoint: Endpoint) async throws(APIError) {
        do {
            try await client.data(endpoint)
            isOffline = false
        } catch {
            handle(error)
            throw error
        }
    }

    /// Sends a write, or queues it when the server can't be reached. Returns
    /// the server's answer when it was sent right away.
    @discardableResult
    func write(_ endpoint: Endpoint) async -> Data? {
        (try? await writeOrThrow(endpoint)) ?? nil
    }

    /// Like `write`, but throws when the server refuses the write for good
    /// (say, a validation error), so the caller can undo it.
    @discardableResult
    func writeOrThrow(_ endpoint: Endpoint) async throws(APIError) -> Data? {
        if await !queue.isEmpty {
            await queue.enqueue(PendingWrite(endpoint))
            await flush()
            return nil
        }
        do {
            let data = try await client.data(endpoint)
            isOffline = false
            return data
        } catch {
            handle(error)
            guard error.isRetryable else { throw error }
            await queue.enqueue(PendingWrite(endpoint))
            pendingWrites = await queue.pending.count
            return nil
        }
    }

    func flush() async {
        guard await !queue.isEmpty else {
            pendingWrites = 0
            return
        }
        pendingWrites = await queue.flush()
        if pendingWrites == 0 { isOffline = false }
    }

    func refreshProfile() async {
        guard let profile: Profile = try? await fetch(.get("profile"), cacheKey: "profile") else { return }
        user = profile.user
        due = profile.due
        AppModel.saveUser(profile.user)
    }

    func refreshInstance() async {
        guard let instance = try? await client.instance() else { return }
        self.instance = instance
        Speaker.shared.configure(models: instance.phononModels)
        AppModel.saveInstance(instance)
    }

    func chooseLanguage(_ code: String) async throws(APIError) {
        struct Body: Encodable { let language: String }
        let user: User = try await send(.send("PUT", "profile/study-language", Body(language: code)))
        self.user = user
        AppModel.saveUser(user)
        vocabularyRevision += 1
        await refreshProfile()
    }

    func loadPendingCount() async {
        pendingWrites = await queue.pending.count
    }

    private func handle(_ error: APIError) {
        switch error {
        case .offline: isOffline = true
        case .unauthenticated: onUnauthenticated()
        default: break
        }
    }
}
