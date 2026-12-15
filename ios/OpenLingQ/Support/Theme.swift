import SwiftUI
import UIKit

extension Color {
    /// Light and dark variants, like the web's `dark:` classes.
    init(light: UIColor, dark: UIColor) {
        self.init(uiColor: UIColor { $0.userInterfaceStyle == .dark ? dark : light })
    }

    // Tailwind's sky-500/20 and amber-400/35 (dark: sky-400/20, amber-300/25), as on the web reader.
    static let newWord = Color(
        light: UIColor(red: 0.055, green: 0.647, blue: 0.914, alpha: 0.20),
        dark: UIColor(red: 0.220, green: 0.741, blue: 0.973, alpha: 0.22)
    )
    static let learningWord = Color(
        light: UIColor(red: 0.984, green: 0.749, blue: 0.141, alpha: 0.35),
        dark: UIColor(red: 0.988, green: 0.827, blue: 0.302, alpha: 0.25)
    )
    /// The web's primary colour, Tailwind sky-600 (dark: sky-400), with white (dark: sky-950) text on it.
    static let brand = Color(
        light: UIColor(red: 0.008, green: 0.518, blue: 0.780, alpha: 1),
        dark: UIColor(red: 0.220, green: 0.741, blue: 0.973, alpha: 1)
    )
    static let onBrand = Color(
        light: .white,
        dark: UIColor(red: 0.031, green: 0.184, blue: 0.286, alpha: 1)
    )

    static let newSwatch = Color(red: 0.055, green: 0.647, blue: 0.914)
    static let learningSwatch = Color(red: 0.984, green: 0.749, blue: 0.141)
    static let knownSwatch = Color(red: 0.063, green: 0.725, blue: 0.506)
}

extension WordStatus {
    var highlight: Color? {
        switch self {
        case .new: .newWord
        case .saved(.learning): .learningWord
        case .saved: nil
        }
    }

    var label: LocalizedStringKey {
        switch self {
        case .new: "New"
        case .saved(let status): status.label
        }
    }
}

extension TermStatus {
    var label: LocalizedStringKey {
        switch self {
        case .learning: "Learning"
        case .known: "Known"
        case .ignored: "Ignored"
        }
    }

    var symbol: String {
        switch self {
        case .learning: "graduationcap"
        case .known: "checkmark.circle"
        case .ignored: "eye.slash"
        }
    }

    var tint: Color {
        switch self {
        case .learning: .learningSwatch
        case .known: .knownSwatch
        case .ignored: .secondary
        }
    }
}

extension LessonKind {
    var label: LocalizedStringKey {
        switch self {
        case .text: "Text"
        case .article: "Article"
        case .book: "Book chapter"
        case .youtube: "YouTube video"
        case .audio: "Recording"
        }
    }
}

extension View {
    /// The main action of a screen, like the web's primary buttons: sky with white text (sky-950 in dark mode).
    func brandProminent() -> some View {
        buttonStyle(.borderedProminent)
            .tint(Color.brand)
            .foregroundStyle(Color.onBrand)
    }
}

enum Haptics {
    @MainActor static func selection() { UISelectionFeedbackGenerator().selectionChanged() }
    @MainActor static func success() { UINotificationFeedbackGenerator().notificationOccurred(.success) }
    @MainActor static func impact() { UIImpactFeedbackGenerator(style: .light).impactOccurred() }
}
