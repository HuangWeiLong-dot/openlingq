import SafariServices
import SwiftUI

/// A web page shown inside the app, for sign-up and the docs.
struct SafariView: UIViewControllerRepresentable {
    let url: URL

    func makeUIViewController(context: Context) -> SFSafariViewController {
        let controller = SFSafariViewController(url: url)
        controller.preferredControlTintColor = .label
        return controller
    }

    func updateUIViewController(_ controller: SFSafariViewController, context: Context) {}
}

/// Opens a URL in an in-app Safari sheet.
struct IdentifiedURL: Identifiable {
    let url: URL
    var id: String { url.absoluteString }
}

/// Shown above screens that display cached data while the server can't be reached.
struct OfflineBanner: View {
    @Environment(Session.self) private var session

    var body: some View {
        if session.isOffline || session.pendingWrites > 0 {
            HStack(spacing: 8) {
                Image(systemName: session.isOffline ? "wifi.slash" : "arrow.triangle.2.circlepath")
                if session.isOffline {
                    Text("Offline: changes will sync")
                } else {
                    Text("Syncing \(session.pendingWrites) changes…")
                }
            }
            .font(.footnote.weight(.medium))
            .foregroundStyle(.secondary)
            .padding(.horizontal, 12)
            .padding(.vertical, 6)
            .background(.thinMaterial, in: Capsule())
            .accessibilityElement(children: .combine)
        }
    }
}

/// A coloured chip naming a word's status.
struct StatusBadge: View {
    let status: WordStatus

    var body: some View {
        Text(status.label)
            .font(.caption.weight(.medium))
            .padding(.horizontal, 8)
            .padding(.vertical, 3)
            .background(background, in: Capsule())
            .foregroundStyle(.primary)
    }

    private var background: Color {
        switch status {
        case .new: .newWord
        case .saved(.learning): .learningWord
        case .saved(.known): .knownSwatch.opacity(0.18)
        case .saved(.ignored): Color.secondary.opacity(0.15)
        }
    }
}

extension View {
    /// Shows an error message in an alert, cleared when dismissed.
    func errorAlert(_ error: Binding<String?>) -> some View {
        alert(
            "Something went wrong",
            isPresented: Binding(get: { error.wrappedValue != nil }, set: { if !$0 { error.wrappedValue = nil } }),
            actions: { Button("OK", role: .cancel) {} },
            message: { Text(error.wrappedValue ?? "") }
        )
    }
}
