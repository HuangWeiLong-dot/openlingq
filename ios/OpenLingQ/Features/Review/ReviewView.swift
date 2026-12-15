import SwiftUI

struct ReviewView: View {
    enum Rating: Int, CaseIterable, Identifiable {
        case again = 1, hard, good, easy
        var id: Int { rawValue }

        var label: LocalizedStringKey {
            switch self {
            case .again: "Again"
            case .hard: "Hard"
            case .good: "Good"
            case .easy: "Easy"
            }
        }

    }

    @Environment(Session.self) private var session
    @State private var cards: [Term]?
    @State private var revealed = false
    @State private var reviewed = 0
    @State private var error: String?
    @State private var loadedRevision = -1

    var body: some View {
        NavigationStack {
            Group {
                if let cards {
                    if let card = cards.first {
                        reviewing(card, remaining: cards.count)
                    } else {
                        finished
                    }
                } else if let error {
                    ContentUnavailableView {
                        Label("Couldn't load", systemImage: "wifi.exclamationmark")
                    } description: {
                        Text(error)
                    } actions: {
                        Button("Try again") { Task { await load() } }
                    }
                } else {
                    ProgressView()
                }
            }
            .navigationTitle("Review")
            .background(Color(.systemGroupedBackground))
            .safeAreaInset(edge: .bottom) { OfflineBanner().padding(.bottom, 8) }
            .task(id: session.user.studyLanguage) { await load() }
            .onAppear {
                if cards?.isEmpty != false, loadedRevision != session.vocabularyRevision { Task { await load() } }
            }
        }
    }

    private func reviewing(_ card: Term, remaining: Int) -> some View {
        let sentence = card.clozeSentence
        return ScrollView {
            VStack(spacing: 20) {
                HStack {
                    Text("\(remaining) left")
                        .font(.subheadline.weight(.medium))
                        .foregroundStyle(.secondary)
                        .contentTransition(.numericText())
                    Spacer()
                    if (card.srsReps ?? 0) == 0 {
                        Text("First review")
                            .font(.caption.weight(.semibold))
                            .padding(.horizontal, 8)
                            .padding(.vertical, 3)
                            .background(Color(.tertiarySystemFill), in: Capsule())
                    }
                }

                Group {
                    if let sentence {
                        ClozeCard(card: card, sentence: sentence, revealed: revealed) { remove(sentence, from: card) }
                    } else {
                        CardView(card: card, revealed: revealed)
                            .onTapGesture { withAnimation(.snappy) { revealed = true } }
                    }
                }
                .id(card.id)
                .transition(.asymmetric(insertion: .move(edge: .trailing).combined(with: .opacity), removal: .move(edge: .leading).combined(with: .opacity)))

                if revealed {
                    VStack(spacing: 10) {
                        Text("How well did you remember it?")
                            .font(.subheadline)
                            .foregroundStyle(.secondary)
                        HStack(spacing: 8) {
                            ForEach(Rating.allCases) { rating in
                                Button {
                                    answer(card, rating)
                                } label: {
                                    Text(rating.label)
                                        .font(.subheadline.weight(.semibold))
                                        .lineLimit(1)
                                        .minimumScaleFactor(0.8)
                                        .frame(maxWidth: .infinity)
                                        .padding(.vertical, 10)
                                }
                                .ratingStyle(rating)
                                .accessibilityIdentifier("rating-\(rating.rawValue)")
                            }
                        }
                    }
                    .transition(.move(edge: .bottom).combined(with: .opacity))
                } else {
                    Button {
                        withAnimation(.snappy) { revealed = true }
                    } label: {
                        (sentence == nil ? Text("Show meaning") : Text("Check"))
                            .font(.headline)
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 8)
                    }
                    .brandProminent()
                    .accessibilityIdentifier("reveal")
                }
            }
            .padding(20)
            .frame(maxWidth: 560)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
        }
        .scrollBounceBehavior(.basedOnSize)
        .scrollDismissesKeyboard(.interactively)
        .onAppear {
            #if DEBUG
            if DebugLaunch.reveal { revealed = true }
            #endif
        }
    }

    private var finished: some View {
        ContentUnavailableView {
            Label(reviewed > 0 ? "Session done" : "Nothing to review", systemImage: reviewed > 0 ? "checkmark.seal" : "rectangle.stack")
        } description: {
            if reviewed > 0 {
                Text("You reviewed \(reviewed) words. See you tomorrow.")
            } else {
                Text("Words you're learning come back here when they're due.")
            }
        } actions: {
            Button("Keep reading") { session.selectedTab = .library }
                .brandProminent()
        }
    }

    private func load() async {
        loadedRevision = session.vocabularyRevision
        if cards == nil, let cached: ReviewSession = session.cache.load("reviews") { cards = cached.cards }
        do {
            let fresh: ReviewSession = try await session.fetch(.get("reviews"), cacheKey: "reviews")
            if fresh.cards.first?.id != cards?.first?.id { revealed = false }
            cards = fresh.cards
            session.due = fresh.cards.count
            error = nil
        } catch {
            if cards == nil { self.error = error.localizedDescription }
        }
    }

    private func answer(_ card: Term, _ rating: Rating) {
        struct Body: Encodable { let termId: Int; let rating: Int }
        Haptics.impact()
        withAnimation(.snappy) {
            cards?.removeFirst()
            revealed = false
        }
        reviewed += 1
        session.due = max(0, session.due - 1)
        session.cache.save(ReviewSession(cards: cards ?? []), "reviews")
        Task { await session.write(.send("POST", "reviews", Body(termId: card.id, rating: rating.rawValue))) }
    }

    /// Drops a mined sentence from the card, here and on the server.
    private func remove(_ sentence: MinedSentence, from card: Term) {
        guard let index = cards?.firstIndex(where: { $0.id == card.id }) else { return }
        withAnimation(.snappy) { cards?[index].sentences?.removeAll { $0.id == sentence.id } }
        session.cache.save(ReviewSession(cards: cards ?? []), "reviews")
        Task { await session.write(.delete("sentences/\(sentence.id)")) }
    }
}

/// Step two of sentence mining: a sentence with the phrase hidden, then
/// checked, with step three, a sentence of your own, underneath.
private struct ClozeCard: View {
    let card: Term
    let sentence: MinedSentence
    let revealed: Bool
    let onRemove: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            VStack(alignment: .leading, spacing: 4) {
                Text("Fill the gap")
                    .font(.headline)
                Text("Say the missing words before you check.")
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
            }
            Text(cloze)
                .font(.system(.title2, design: .serif))
                .accessibilityLabel(Text(revealed ? sentence.text : sentence.blanked(with: "…")))
                .accessibilityIdentifier("cloze")
            if let translation = sentence.translation, !translation.isEmpty {
                Text(translation)
                    .foregroundStyle(.secondary)
            }
            if revealed {
                answer
                YourSentence(card: card)
                Button(action: onRemove) {
                    Label("Remove this sentence", systemImage: "trash")
                        .font(.footnote)
                }
                .buttonStyle(.borderless)
                .tint(.secondary)
                .accessibilityIdentifier("remove-sentence")
            }
        }
        .padding(24)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 24, style: .continuous))
        .shadow(color: .black.opacity(0.06), radius: 12, y: 6)
    }

    /// The word and its meaning, once checked.
    private var answer: some View {
        HStack(alignment: .firstTextBaseline, spacing: 6) {
            Text(card.text)
                .fontWeight(.semibold)
                .accessibilityIdentifier("cloze-word")
            if let meaning = card.meaning ?? card.lemma?.meaning, !meaning.isEmpty {
                Text("· \(meaning)")
                    .foregroundStyle(.secondary)
            }
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 8)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color(.tertiarySystemFill), in: RoundedRectangle(cornerRadius: 10, style: .continuous))
    }

    /// The sentence with a blank line about as long as the phrase, or the phrase highlighted once checked.
    private var cloze: AttributedString {
        guard let range = sentence.phraseRange else { return AttributedString(sentence.text) }
        var middle: AttributedString
        if revealed {
            middle = AttributedString(sentence.phrase)
            middle.backgroundColor = .learningWord
        } else {
            middle = AttributedString(String(repeating: "\u{2007}", count: max(3, sentence.phrase.count)))
            middle.underlineStyle = Text.LineStyle(pattern: .solid, color: .secondary)
        }
        return AttributedString(String(sentence.text[..<range.lowerBound])) + middle
            + AttributedString(String(sentence.text[range.upperBound...]))
    }
}

/// Step three: reuse the phrase in a sentence of your own, which joins the card.
private struct YourSentence: View {
    @Environment(Session.self) private var session
    let card: Term

    @State private var text = ""
    @State private var error: String?
    @State private var sending = false
    @State private var added = false

    private var trimmed: String { text.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        if added {
            Label("Added: it comes back in a later review.", systemImage: "checkmark")
                .font(.subheadline)
                .foregroundStyle(.secondary)
                .accessibilityIdentifier("own-added")
        } else {
            VStack(alignment: .leading, spacing: 8) {
                VStack(alignment: .leading, spacing: 2) {
                    Text("Ask a different question")
                        .font(.subheadline.weight(.semibold))
                    Text("Write a new sentence with “\(card.text)”. Later reviews will use it too.")
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                }
                HStack(spacing: 8) {
                    TextField("Your sentence", text: $text)
                        .submitLabel(.done)
                        .onSubmit(add)
                        .padding(10)
                        .background(Color(.tertiarySystemFill), in: RoundedRectangle(cornerRadius: 10, style: .continuous))
                        .accessibilityIdentifier("own-sentence")
                    Button("Add", action: add)
                        .buttonStyle(.bordered)
                        .tint(.primary)
                        .disabled(trimmed.isEmpty || sending)
                        .accessibilityIdentifier("own-add")
                }
                if let error {
                    Text(error)
                        .font(.footnote)
                        .foregroundStyle(.red)
                        .accessibilityIdentifier("own-error")
                }
            }
        }
    }

    private func add() {
        struct Body: Encodable {
            let language, text, sentence: String
            let own: Bool
        }
        guard !trimmed.isEmpty, !sending else { return }
        sending = true
        error = nil
        let body = Body(language: card.language, text: card.text, sentence: trimmed, own: true)
        Task {
            do {
                let _: Mined = try await session.send(.send("POST", "sentences", body))
                withAnimation(.snappy) { added = true }
            } catch {
                self.error = error.localizedDescription
            }
            sending = false
        }
    }
}

private struct CardView: View {
    let card: Term
    let revealed: Bool

    var body: some View {
        VStack(spacing: 18) {
            Spacer(minLength: 0)
            Text(card.text)
                .font(.system(size: 40, weight: .bold, design: .serif))
                .multilineTextAlignment(.center)
                .minimumScaleFactor(0.5)
                .accessibilityIdentifier("card-word")
            if let lemma = card.lemma, revealed {
                Text("A form of \(lemma.text)")
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
            }
            if revealed {
                Divider().padding(.horizontal, 40)
                if let meaning = card.meaning ?? card.lemma?.meaning, !meaning.isEmpty {
                    Text(meaning)
                        .font(.title3)
                        .multilineTextAlignment(.center)
                } else {
                    Text("No meaning saved.")
                        .foregroundStyle(.secondary)
                }
                if let context = card.context, !context.isEmpty {
                    highlighted(context)
                        .font(.system(.body, design: .serif))
                        .foregroundStyle(.secondary)
                        .multilineTextAlignment(.center)
                }
            } else {
                Text("Tap to show the meaning")
                    .font(.footnote)
                    .foregroundStyle(.tertiary)
            }
            Spacer(minLength: 0)
        }
        .padding(24)
        .frame(maxWidth: .infinity, minHeight: 320)
        .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 24, style: .continuous))
        .shadow(color: .black.opacity(0.06), radius: 12, y: 6)
        .contentShape(Rectangle())
        .accessibilityAddTraits(.isButton)
    }

    /// The example sentence with the word in bold.
    private func highlighted(_ context: String) -> Text {
        var text = AttributedString(context)
        if let range = text.range(of: card.text, options: [.caseInsensitive, .diacriticInsensitive]) {
            text[range].inlinePresentationIntent = .stronglyEmphasized
            text[range].foregroundColor = .primary
        }
        return Text(text)
    }
}

private extension View {
    /// Like the web: Again is destructive, Good is the primary action, Hard and Easy are outlined.
    @ViewBuilder func ratingStyle(_ rating: ReviewView.Rating) -> some View {
        switch rating {
        case .again: buttonStyle(.borderedProminent).tint(.red)
        case .good: brandProminent()
        case .hard, .easy: buttonStyle(.bordered).tint(.primary)
        }
    }
}
