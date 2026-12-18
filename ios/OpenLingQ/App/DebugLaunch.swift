#if DEBUG
import Foundation

/// Launch arguments for development and screenshots, honored only in debug
/// builds, e.g. `-OLQServer http://localhost:8000 -OLQEmail … -OLQPassword …
/// -OLQTab library -OLQLesson 1 -OLQWord zorro -OLQSetStatus known`.
enum DebugLaunch {
    private static var defaults: UserDefaults { .standard }

    static var reset: Bool { defaults.bool(forKey: "OLQReset") }
    static var server: String? { defaults.string(forKey: "OLQServer") }
    static var email: String? { defaults.string(forKey: "OLQEmail") }
    static var password: String? { defaults.string(forKey: "OLQPassword") }
    static var tab: AppTab? { defaults.string(forKey: "OLQTab").flatMap(AppTab.init(rawValue:)) }
    static var lesson: Int? { defaults.object(forKey: "OLQLesson") == nil ? nil : defaults.integer(forKey: "OLQLesson") }
    static var course: Int? { defaults.object(forKey: "OLQCourse") == nil ? nil : defaults.integer(forKey: "OLQCourse") }
    static var word: String? { defaults.string(forKey: "OLQWord") }
    static var setStatus: TermStatus? { defaults.string(forKey: "OLQSetStatus").flatMap(TermStatus.init(rawValue:)) }
    static var reveal: Bool { defaults.bool(forKey: "OLQReveal") }
    static var sheet: String? { defaults.string(forKey: "OLQSheet") }
    static var pickLanguage: Bool { defaults.bool(forKey: "OLQPickLanguage") }
    /// `courses`, or a course's slug to open its path from Home.
    static var guided: String? { defaults.string(forKey: "OLQGuided") }
    /// A guided lesson (or a unit's test) to play once the path opens.
    static var guidedLesson: Int? { defaults.object(forKey: "OLQGuidedLesson") == nil ? nil : defaults.integer(forKey: "OLQGuidedLesson") }
    static var guidedTest: Int? { defaults.object(forKey: "OLQGuidedTest") == nil ? nil : defaults.integer(forKey: "OLQGuidedTest") }
    /// Pretend no voice can read the course's language, to see the meaning instead.
    static var noVoice: Bool { defaults.bool(forKey: "OLQNoVoice") }
}

extension AppModel {
    /// Signs in with the launch arguments' account when nobody is signed in.
    func debugSignIn() async {
        guard session == nil, let server = DebugLaunch.server.flatMap(ServerAddress.normalize),
              let email = DebugLaunch.email, let password = DebugLaunch.password
        else { return }
        do {
            let instance = try await APIClient(server: server).instance()
            try await signIn(server: server, instance: instance, email: email, password: password)
        } catch {
            print("Debug sign-in failed: \(error)")
        }
    }
}
#endif
