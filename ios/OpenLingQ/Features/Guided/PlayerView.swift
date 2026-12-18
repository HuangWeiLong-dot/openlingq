import SwiftUI

/// Plays a lesson or a unit test full screen, then shows the results.
struct PlayerView: View {
    @Environment(Session.self) private var session
    @Environment(\.dismiss) private var dismiss
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var model: PlayerModel

    init(request: PlayRequest, backend: GuidedBackend) {
        _model = State(initialValue: PlayerModel(request, backend: backend))
    }

    var body: some View {
        NavigationStack {
            content
                .navigationTitle(model.title)
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    if !isResults {
                        ToolbarItem(placement: .cancellationAction) {
                            Button {
                                Speaker.shared.stop()
                                dismiss()
                            } label: {
                                Label("Leave the lesson", systemImage: "xmark")
                            }
                            .accessibilityIdentifier("player-quit")
                        }
                    }
                }
                .background(Color(.systemGroupedBackground))
        }
        .task {
            async let voices: Void = Speaker.shared.loadSystemVoices()
            await model.load()
            // Not after the system's voices: listing them can take long.
            if let language = model.attempt?.course.language { Speaker.shared.prepare(language) }
            await voices
        }
        .onDisappear { Speaker.shared.stop() }
    }

    private var isResults: Bool {
        if case .results = model.phase { return true }
        return false
    }

    @ViewBuilder private var content: some View {
        switch model.phase {
        case .loading, .finishing:
            ProgressView()
                .frame(maxWidth: .infinity, maxHeight: .infinity)
        case .failed(let message):
            ContentUnavailableView {
                Label("Couldn't load", systemImage: "wifi.exclamationmark")
            } description: {
                Text(message)
            } actions: {
                Button("Try again") {
                    Task {
                        if model.attempt == nil || model.current != nil { await model.load() } else { await model.finish() }
                    }
                }
                .brandProminent()
            }
        case .intro:
            if let attempt = model.attempt {
                IntroView(attempt: attempt) { model.begin() }
            }
        case .playing:
            if let exercise = model.current, let attempt = model.attempt {
                ExerciseScreen(model: model, attempt: attempt, exercise: exercise)
                    .id(model.turn)
                    .transition(reduceMotion ? .opacity : .asymmetric(insertion: .move(edge: .trailing).combined(with: .opacity), removal: .opacity))
            }
        case .results(let completion):
            ResultsView(completion: completion, attempt: model.attempt, onNext: { next in
                Task { await model.play(.lesson(next.id)) }
            }, onReview: {
                session.selectedTab = .review
                dismiss()
            }, onClose: { dismiss() })
        case .savedOffline:
            ContentUnavailableView {
                Label("Saved on this device", systemImage: "wifi.slash")
            } description: {
                Text("You're offline. Your results are sent, and your XP counted, as soon as the server is back.")
            } actions: {
                Button("Back to the course") { dismiss() }
                    .brandProminent()
            }
        }
    }
}

// MARK: Intro

/// Before a lesson: its tip, and the words it teaches.
private struct IntroView: View {
    let attempt: Attempt
    let onBegin: () -> Void

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                VStack(alignment: .leading, spacing: 4) {
                    Text(attempt.unit.title)
                        .font(.subheadline)
                        .foregroundStyle(.secondary)
                    Text(attempt.lesson?.title ?? "")
                        .font(.title2.bold())
                        .accessibilityAddTraits(.isHeader)
                }
                if let tip = attempt.lesson?.tip, !tip.isEmpty {
                    VStack(alignment: .leading, spacing: 6) {
                        Label("Tip", systemImage: "lightbulb")
                            .font(.subheadline.weight(.semibold))
                        Text(tip)
                            .font(.body)
                    }
                    .padding(14)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color(.tertiarySystemFill), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                    .accessibilityElement(children: .combine)
                }
                if let words = attempt.newWords, !words.isEmpty {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("New words in this lesson")
                            .font(.headline)
                            .accessibilityAddTraits(.isHeader)
                        ForEach(words, id: \.text) { word in
                            HStack(alignment: .firstTextBaseline, spacing: 8) {
                                ListenButton(text: word.text, language: attempt.course.language, compact: true)
                                VStack(alignment: .leading, spacing: 1) {
                                    Text(word.text)
                                        .font(.body.weight(.semibold))
                                        .environment(\.locale, Locale(identifier: attempt.course.language))
                                    Text(word.gloss)
                                        .font(.subheadline)
                                        .foregroundStyle(.secondary)
                                }
                                .accessibilityElement(children: .combine)
                            }
                        }
                    }
                }
            }
            .padding(20)
            .frame(maxWidth: 640, alignment: .leading)
            .frame(maxWidth: .infinity)
        }
        .safeAreaInset(edge: .bottom) {
            Button(action: onBegin) {
                Text("Begin")
                    .font(.headline)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 8)
            }
            .brandProminent()
            .keyboardShortcut(.defaultAction)
            .padding(.horizontal, 20)
            .padding(.vertical, 12)
            .frame(maxWidth: 640)
            .frame(maxWidth: .infinity)
            .background(.bar)
            .accessibilityIdentifier("player-begin")
        }
    }
}

// MARK: Exercise

/// One exercise: the question, the answer being made, then the verdict.
private struct ExerciseScreen: View {
    @Environment(Session.self) private var session
    let model: PlayerModel
    let attempt: Attempt
    let exercise: Exercise

    @State private var draft: AnswerDraft?
    @AccessibilityFocusState private var headingFocused: Bool

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                progress
                if model.inRetryRound {
                    Label("Your mistakes, once more", systemImage: "arrow.counterclockwise")
                        .font(.subheadline.weight(.medium))
                        .accessibilityIdentifier("retry-round")
                }
                Text(instruction)
                    .font(.title3.weight(.semibold))
                    .accessibilityAddTraits(.isHeader)
                    .accessibilityFocused($headingFocused)
                    .accessibilityIdentifier("instruction")
                ExerciseBody(
                    exercise: exercise,
                    attempt: attempt,
                    disabled: model.result != nil || model.sending,
                    result: model.result,
                    draft: $draft,
                    onSubmit: submit
                )
                if let error = model.error {
                    Label(error, systemImage: "exclamationmark.circle")
                        .font(.subheadline)
                        .foregroundStyle(.red)
                        .accessibilityIdentifier("player-error")
                }
                if let result = model.result {
                    FeedbackView(result: result, language: exercise.answerLanguage)
                }
            }
            .padding(20)
            .frame(maxWidth: 640, alignment: .leading)
            .frame(maxWidth: .infinity)
        }
        .scrollDismissesKeyboard(.interactively)
        .safeAreaInset(edge: .bottom) { actions }
        .onAppear { headingFocused = true }
        .onChange(of: model.result) { _, result in
            guard let result else { return }
            if result.verdict.isRight { Haptics.success() } else { Haptics.impact() }
            AccessibilityNotification.Announcement(announcement(result)).post()
        }
    }

    private var progress: some View {
        HStack(spacing: 10) {
            ProgressView(value: model.progress)
                .tint(Color.brand)
            Text(verbatim: "\(model.number)/\(model.total)")
                .font(.footnote)
                .monospacedDigit()
                .foregroundStyle(.secondary)
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Text("Exercise \(model.number) of \(model.total)"))
        .accessibilityIdentifier("player-progress")
    }

    private var actions: some View {
        HStack(spacing: 12) {
            if model.result == nil, exercise.skippable {
                Button {
                    submit(.skip)
                } label: {
                    exercise.type == .listen ? Text("Can't listen now") : Text("Can't speak now")
                }
                .buttonStyle(.bordered)
                .tint(.primary)
                .disabled(model.sending)
                .accessibilityIdentifier("player-skip")
            }
            Spacer(minLength: 0)
            if model.result != nil {
                Button {
                    Task { await model.next() }
                } label: {
                    Text("Continue")
                        .font(.headline)
                        .frame(minWidth: 140)
                        .padding(.vertical, 6)
                }
                .brandProminent()
                .keyboardShortcut(.defaultAction)
                .accessibilityIdentifier("player-continue")
            } else if exercise.type != .match {
                Button {
                    if let draft { submit(draft) }
                } label: {
                    HStack(spacing: 6) {
                        if model.sending { ProgressView() }
                        Text("Check")
                    }
                    .font(.headline)
                    .frame(minWidth: 140)
                    .padding(.vertical, 6)
                }
                .checkStyle(enabled: draft != nil && !model.sending)
                .keyboardShortcut(.defaultAction)
                .disabled(draft == nil || model.sending)
                .accessibilityIdentifier("player-check")
            }
        }
        .padding(.horizontal, 20)
        .padding(.vertical, 12)
        .frame(maxWidth: 640)
        .frame(maxWidth: .infinity)
        .background(.bar)
    }

    private func submit(_ answer: AnswerDraft) {
        Task { await model.submit(answer) }
    }

    private var instruction: String {
        let answerIn = languageName(exercise.answerLanguage)
        switch exercise.type {
        case .choose: return String(localized: "Choose the right translation")
        case .translate: return String(localized: "Write this in \(answerIn)")
        case .build: return String(localized: "Build the sentence in \(answerIn)")
        case .match: return String(localized: "Match the pairs")
        case .gap: return exercise.picksFromChoices ? String(localized: "Choose the missing word") : String(localized: "Fill in the gap")
        case .listen:
            if !Speaker.shared.hasVoice(exercise.promptLanguage) {
                return exercise.mode == "pick"
                    ? String(localized: "Which sentence means this?")
                    : String(localized: "Write this in \(languageName(exercise.promptLanguage))")
            }
            return exercise.mode == "pick" ? String(localized: "Which sentence do you hear?") : String(localized: "Write what you hear")
        case .speak: return String(localized: "Say this sentence")
        }
    }

    private func announcement(_ result: AnswerResult) -> String {
        var parts = [FeedbackView.verdictText(result.verdict)]
        if result.showsExpected { parts.append(result.expected) }
        if result.retry { parts.append(String(localized: "It comes back at the end of the lesson.")) }
        return parts.joined(separator: " ")
    }
}

// MARK: Feedback

/// The verdict, in words and with an icon as well as a colour.
struct FeedbackView: View {
    let result: AnswerResult
    let language: String

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            Image(systemName: symbol)
                .font(.title3)
                .foregroundStyle(tint)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 4) {
                Text(Self.verdictText(result.verdict))
                    .font(.headline)
                    .accessibilityIdentifier("verdict")
                if let note {
                    Text(note)
                        .font(.subheadline)
                }
                if result.showsExpected {
                    HStack(alignment: .firstTextBaseline, spacing: 4) {
                        if result.note == .none {
                            Text("Right answer:")
                                .foregroundStyle(.secondary)
                        }
                        Text(result.expected)
                            .fontWeight(.semibold)
                            .accessibilityIdentifier("expected")
                    }
                    .font(.subheadline)
                }
                if result.retry {
                    Text("It comes back at the end of the lesson.")
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                }
            }
            Spacer(minLength: 0)
        }
        .padding(14)
        .background(tint.opacity(0.12), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(tint.opacity(0.4)))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("feedback")
    }

    static func verdictText(_ verdict: Verdict) -> String {
        switch verdict {
        case .correct, .nearMiss: String(localized: "Correct!")
        case .wrong: String(localized: "Not quite")
        case .skipped: String(localized: "Skipped")
        }
    }

    private var note: String? { Self.noteText(result.note) }

    /// Why a near miss passed, in words; nil for no note (or one this app doesn't know).
    static func noteText(_ note: AnswerResult.Note) -> String? {
        switch note {
        case .none: nil
        case .typo: String(localized: "You have a typo:")
        case .accent: String(localized: "Watch the accents:")
        case .spelling: String(localized: "Watch the spelling:")
        case .speech: String(localized: "Close enough. It reads:")
        case .match: String(localized: "All matched.")
        }
    }

    private var symbol: String {
        switch result.verdict {
        case .correct, .nearMiss: "checkmark.circle.fill"
        case .wrong: "exclamationmark.triangle.fill"
        case .skipped: "arrow.right.circle"
        }
    }

    private var tint: Color {
        switch result.verdict {
        case .correct, .nearMiss: .knownSwatch
        case .wrong: .red
        case .skipped: .secondary
        }
    }
}

private extension View {
    /// The primary colour once there is an answer to check; a plain grey button until then, so it shows.
    @ViewBuilder func checkStyle(enabled: Bool) -> some View {
        if enabled {
            brandProminent()
        } else {
            buttonStyle(.bordered).tint(.secondary)
        }
    }
}
