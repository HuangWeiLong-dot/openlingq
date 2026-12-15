import Network
import Observation

/// Whether the device has a network path, to replay offline writes the moment it's back.
@MainActor @Observable
final class Connectivity {
    private(set) var isOnline = true
    @ObservationIgnored var onReconnect: (() -> Void)?
    @ObservationIgnored private let monitor = NWPathMonitor()

    init() {
        monitor.pathUpdateHandler = { [weak self] path in
            let online = path.status == .satisfied
            Task { @MainActor in self?.update(online) }
        }
        monitor.start(queue: DispatchQueue(label: "com.openlingq.connectivity"))
    }

    private func update(_ online: Bool) {
        let reconnected = online && !isOnline
        isOnline = online
        if reconnected { onReconnect?() }
    }
}
