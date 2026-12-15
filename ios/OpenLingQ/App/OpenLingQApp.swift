import SwiftUI

@main
struct OpenLingQApp: App {
    @State private var app = AppModel()
    @Environment(\.scenePhase) private var scenePhase

    init() {
        // The accent colour is yellow, which is unreadable as text on white:
        // alerts and plain controls use the label colour instead, like the web.
        UIView.appearance(whenContainedInInstancesOf: [UIAlertController.self]).tintColor = .label
    }

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(app)
                .task {
                    #if DEBUG
                    await app.debugSignIn()
                    #endif
                }
        }
        .onChange(of: scenePhase) { _, phase in
            if phase == .active { Task { await app.becameActive() } }
        }
    }
}

struct RootView: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        Group {
            if let session = app.session {
                SignedInView()
                    .environment(session)
                    .id(ObjectIdentifier(session))
            } else {
                OnboardingView()
            }
        }
        .tint(.primary)
    }
}

private struct SignedInView: View {
    @Environment(Session.self) private var session

    var body: some View {
        if session.user.studyLanguage == nil || forcePicker {
            NavigationStack {
                LanguagePickerView(isOnboarding: true)
            }
        } else {
            MainTabView()
        }
    }

    private var forcePicker: Bool {
        #if DEBUG
        DebugLaunch.pickLanguage
        #else
        false
        #endif
    }
}

struct MainTabView: View {
    @Environment(Session.self) private var session

    var body: some View {
        @Bindable var session = session
        TabView(selection: $session.selectedTab) {
            Tab("Home", systemImage: "house", value: AppTab.home) {
                HomeView()
            }
            Tab("Library", systemImage: "books.vertical", value: AppTab.library) {
                LibraryView()
            }
            Tab("Vocabulary", systemImage: "character.book.closed", value: AppTab.vocabulary) {
                VocabularyView()
            }
            Tab("Review", systemImage: "rectangle.stack", value: AppTab.review) {
                ReviewView()
            }
            .badge(session.due)
            Tab("Settings", systemImage: "gearshape", value: AppTab.settings) {
                SettingsView()
            }
        }
        .onAppear {
            #if DEBUG
            if let tab = DebugLaunch.tab { session.selectedTab = tab }
            #endif
        }
    }
}
