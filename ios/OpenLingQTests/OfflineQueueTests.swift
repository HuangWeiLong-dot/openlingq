import Foundation
import Testing
@testable import OpenLingQ

/// Records what was sent and fails on demand, like a flaky network.
private actor FakeServer {
    var received: [String] = []
    var down = false
    var failOnce: Set<String> = []

    func receive(_ write: PendingWrite) -> OfflineQueue.Outcome {
        if down { return .retryLater }
        if failOnce.remove(write.path) != nil { return .retryLater }
        received.append(write.path)
        return .done
    }

    func setDown(_ down: Bool) { self.down = down }
    func failOnce(_ path: String) { failOnce.insert(path) }
}

struct OfflineQueueTests {
    private let file = FileManager.default.temporaryDirectory.appending(path: "queue-\(UUID().uuidString).json")

    private func write(_ path: String) -> PendingWrite {
        PendingWrite(.send("POST", path, ["n": path]))
    }

    @Test func replaysInOrder() async {
        let server = FakeServer()
        let queue = OfflineQueue(file: file) { await server.receive($0) }
        for path in ["terms", "reviews", "lessons/1/completion"] { await queue.enqueue(write(path)) }

        let left = await queue.flush()

        #expect(left == 0)
        #expect(await server.received == ["terms", "reviews", "lessons/1/completion"])
    }

    @Test func stopsAtTheFirstWriteToRetry() async {
        let server = FakeServer()
        await server.failOnce("b")
        let queue = OfflineQueue(file: file) { await server.receive($0) }
        for path in ["a", "b", "c"] { await queue.enqueue(write(path)) }

        #expect(await queue.flush() == 2)
        #expect(await server.received == ["a"])

        #expect(await queue.flush() == 0)
        #expect(await server.received == ["a", "b", "c"])
    }

    @Test func survivesARelaunch() async {
        let server = FakeServer()
        await server.setDown(true)
        let first = OfflineQueue(file: file) { await server.receive($0) }
        for path in ["one", "two", "three"] { await first.enqueue(write(path)) }
        await first.flush()

        await server.setDown(false)
        let relaunched = OfflineQueue(file: file) { await server.receive($0) }
        #expect(await relaunched.pending.map(\.path) == ["one", "two", "three"])
        await relaunched.flush()
        #expect(await server.received == ["one", "two", "three"])
        #expect(await OfflineQueue(file: file).isEmpty)
    }

    @Test func keepsTheBody() async throws {
        let queue = OfflineQueue(file: file)
        await queue.enqueue(PendingWrite(.send("POST", "reviews", ["term_id": 3, "rating": 4])))
        let saved = try #require(await OfflineQueue(file: file).pending.first?.body)
        let body = try JSONDecoder().decode([String: Int].self, from: saved)
        #expect(body == ["term_id": 3, "rating": 4])
    }
}
