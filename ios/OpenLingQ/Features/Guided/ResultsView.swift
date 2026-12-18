import SwiftUI

/// After a lesson or a test: the score, the XP and streak, the words added,
/// and what to look at again.
struct ResultsView: View {
    let completion: GuidedCompletion
    let attempt: Attempt?
    let onNext: (PathLesson) -> Void
    let onReview: () -> Void
    let onClose: () -> Void

    @AccessibilityFocusState private var titleFocused: Bool

    private var failedTest: Bool { completion.kind == .test && !completion.passed }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                VStack(alignment: .leading, spacing: 8) {
                    Image(systemName: failedTest ? "leaf" : "star.fill")
                        .font(.system(size: 44))
                        .foregroundStyle(failedTest ? Color.knownSwatch : Color.orange)
                        .accessibilityHidden(true)
                    Group {
                        if completion.kind == .lesson {
                            Text("Lesson complete")
                        } else if completion.passed {
                            Text("Unit test passed")
                        } else {
                            Text("Not this time")
                        }
                    }
                    .font(.largeTitle.bold())
                    .accessibilityAddTraits(.isHeader)
                    .accessibilityFocused($titleFocused)
                    .accessibilityIdentifier("results-title")
                    if failedTest {
                        Text("You need \((attempt?.passMark ?? 0.8).formatted(.percent)) right to skip ahead. The lessons will get you there.")
                            .foregroundStyle(.secondary)
                    }
                }

                VStack(spacing: 10) {
                    stat("rosette", Text("\(completion.score) of \(completion.total) right on the first try"))
                    stat("flame.fill", (Text("+\(completion.xp) XP") + Text(verbatim: " · ") + streak), tint: .orange)
                        .accessibilityIdentifier("results-xp")
                    stat("text.badge.plus", wordsAdded)
                    if completion.stats.goalMet {
                        stat("target", Text("Daily goal reached"), tint: .orange)
                    }
                }

                if let mistakes = completion.mistakes, !mistakes.isEmpty {
                    VStack(alignment: .leading, spacing: 12) {
                        Text("What to look at again")
                            .font(.headline)
                            .accessibilityAddTraits(.isHeader)
                        ForEach(mistakes, id: \.exerciseId) { mistake in
                            VStack(alignment: .leading, spacing: 3) {
                                Text(mistake.prompt)
                                    .fontWeight(.medium)
                                if !mistake.given.isEmpty, mistake.type != "match" {
                                    HStack(alignment: .firstTextBaseline, spacing: 4) {
                                        Text("You answered:").foregroundStyle(.secondary)
                                        Text(mistake.given).strikethrough()
                                    }
                                }
                                if !mistake.expected.isEmpty {
                                    HStack(alignment: .firstTextBaseline, spacing: 4) {
                                        Text("Right answer:").foregroundStyle(.secondary)
                                        Text(mistake.expected).fontWeight(.semibold)
                                    }
                                }
                            }
                            .font(.subheadline)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .accessibilityElement(children: .combine)
                            if mistake != mistakes.last { Divider() }
                        }
                    }
                    .padding(16)
                    .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 14, style: .continuous))
                }
            }
            .padding(20)
            .frame(maxWidth: 640, alignment: .leading)
            .frame(maxWidth: .infinity)
        }
        .safeAreaInset(edge: .bottom) {
            VStack(spacing: 10) {
                if let next = completion.next {
                    Button {
                        onNext(next)
                    } label: {
                        Text("Next lesson: \(next.title)")
                            .font(.headline)
                            .lineLimit(2)
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 8)
                    }
                    .brandProminent()
                    .keyboardShortcut(.defaultAction)
                    .accessibilityIdentifier("results-next")
                }
                HStack(spacing: 10) {
                    if completion.wordsAdded > 0 {
                        Button(action: onReview) {
                            Text("Review your words").lineLimit(1).minimumScaleFactor(0.8).frame(maxWidth: .infinity)
                        }
                        .buttonStyle(.bordered)
                        .tint(.primary)
                    }
                    Button(action: onClose) {
                        Text("Back to the course").lineLimit(1).minimumScaleFactor(0.8).frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.bordered)
                    .tint(.primary)
                    .accessibilityIdentifier("results-close")
                }
                .controlSize(.large)
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 12)
            .frame(maxWidth: 640)
            .frame(maxWidth: .infinity)
            .background(.bar)
        }
        .onAppear {
            titleFocused = true
            if !failedTest { Haptics.success() }
        }
    }

    private var streak: Text {
        completion.stats.streak == 0 ? Text("No streak yet") : Text("\(completion.stats.streak)-day streak")
    }

    private var wordsAdded: Text {
        completion.wordsAdded == 0 ? Text("No new words for your vocabulary") : Text("\(completion.wordsAdded) new words in your vocabulary")
    }

    private func stat(_ symbol: String, _ text: Text, tint: Color = .primary) -> some View {
        HStack(spacing: 12) {
            Image(systemName: symbol)
                .foregroundStyle(tint)
                .frame(width: 24)
                .accessibilityHidden(true)
            text
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
        .accessibilityElement(children: .combine)
    }
}
