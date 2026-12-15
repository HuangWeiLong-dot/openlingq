import SwiftUI

/// Everything about the tapped word: its status, meaning and dictionary definitions.
struct WordSheet: View {
    let model: ReaderModel

    var body: some View {
        if let key = model.selectedKey {
            WordPanel(model: model, key: key, context: model.selectedContext)
                .id(key)
        }
    }
}

private struct WordPanel: View {
    let model: ReaderModel
    let key: String
    let context: String?

    @State private var meaning = ""
    @State private var entry: LookupEntry?
    @State private var lookedUp = false
    @FocusState private var editingMeaning: Bool

    private var term: TermView? { model.terms[key] }
    private var status: WordStatus { model.status(of: key) }
    private var language: String { model.lesson?.language ?? "en" }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                header
                statusButtons
                meaningField
                definitions
                if let context {
                    Text(context)
                        .font(.system(.callout, design: .serif))
                        .foregroundStyle(.secondary)
                        .padding(.leading, 12)
                        .overlay(alignment: .leading) {
                            Rectangle().fill(.quaternary).frame(width: 3)
                        }
                        .environment(\.layoutDirection, model.language?.rtl == true ? .rightToLeft : .leftToRight)
                }
                links
            }
            .padding(20)
            .padding(.top, 8)
        }
        .scrollBounceBehavior(.basedOnSize)
        .onAppear { meaning = term?.meaning ?? "" }
        .onDisappear(perform: saveMeaning)
        .task { entry = await model.lookup(key); lookedUp = true }
    }

    private var header: some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            VStack(alignment: .leading, spacing: 4) {
                Text(key)
                    .font(.system(.largeTitle, design: .serif).bold())
                    .textSelection(.enabled)
                    .accessibilityIdentifier("word-title")
                if let lemma = term?.lemma ?? entry?.lemma, !lemma.isEmpty, lemma != key {
                    Text("A form of \(lemma)")
                        .font(.subheadline)
                        .foregroundStyle(.secondary)
                }
            }
            Button {
                model.speak(key)
            } label: {
                Image(systemName: "speaker.wave.2")
            }
            .buttonStyle(.borderless)
            .accessibilityLabel(Text("Listen"))
            Spacer()
            StatusBadge(status: status)
        }
    }

    private var statusButtons: some View {
        HStack(spacing: 8) {
            StatusButton(label: "New", symbol: "sparkle", selected: status == .new, tint: .newSwatch) {
                Task { await model.forget(key) }
            }
            ForEach(TermStatus.allCases, id: \.self) { option in
                StatusButton(
                    label: option == .ignored ? "Ignore" : option.label,
                    symbol: option.symbol,
                    selected: status == .saved(option),
                    tint: option.tint
                ) {
                    editingMeaning = false
                    Task { await model.save(key, status: option, meaning: changedMeaning, context: context) }
                }
                .accessibilityIdentifier("status-\(option.rawValue)")
            }
        }
    }

    private var meaningField: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Meaning")
                .font(.footnote.weight(.semibold))
                .foregroundStyle(.secondary)
            TextField("Your own translation or note", text: $meaning, axis: .vertical)
                .lineLimit(1...4)
                .focused($editingMeaning)
                .submitLabel(.done)
                .onSubmit(saveMeaning)
                .onChange(of: meaning) { _, value in
                    // A vertical text field inserts the return key; treat it as done.
                    if value.contains("\n") {
                        meaning = value.replacingOccurrences(of: "\n", with: "")
                        editingMeaning = false
                        saveMeaning()
                    }
                }
                .padding(12)
                .background(Color(.tertiarySystemFill), in: RoundedRectangle(cornerRadius: 10, style: .continuous))
                .accessibilityIdentifier("meaning")
        }
    }

    @ViewBuilder private var definitions: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Dictionary")
                .font(.footnote.weight(.semibold))
                .foregroundStyle(.secondary)
            if !lookedUp {
                VStack(alignment: .leading, spacing: 6) {
                    Text("A definition that is loading").redacted(reason: .placeholder)
                    Text("Another one").redacted(reason: .placeholder)
                }
            } else if let definitions = entry?.definitions.filter({ $0.text?.isEmpty == false }), !definitions.isEmpty {
                ForEach(Array(definitions.prefix(8).enumerated()), id: \.offset) { index, definition in
                    Button {
                        meaning = definition.text ?? ""
                        saveMeaning()
                    } label: {
                        HStack(alignment: .firstTextBaseline, spacing: 8) {
                            Text("\(index + 1).")
                                .monospacedDigit()
                                .foregroundStyle(.secondary)
                            VStack(alignment: .leading, spacing: 2) {
                                if let part = definition.partOfSpeech, !part.isEmpty {
                                    Text(part).font(.caption).italic().foregroundStyle(.secondary)
                                }
                                Text(definition.text ?? "")
                                    .foregroundStyle(.primary)
                                    .multilineTextAlignment(.leading)
                            }
                            Spacer(minLength: 0)
                            Image(systemName: "plus.circle")
                                .foregroundStyle(.tint)
                                .accessibilityLabel(Text("Use as meaning"))
                        }
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                }
            } else {
                Text("No definitions found. Try the links below.")
                    .foregroundStyle(.secondary)
            }
        }
    }

    private var links: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) {
                ForEach(dictionaries, id: \.name) { link in
                    Link(destination: link.url) {
                        Label(link.name, systemImage: "arrow.up.right")
                            .font(.footnote.weight(.medium))
                    }
                    .buttonStyle(.bordered)
                    .buttonBorderShape(.capsule)
                }
            }
        }
    }

    private var dictionaries: [(name: String, url: URL)] {
        let q = key.addingPercentEncoding(withAllowedCharacters: .urlPathAllowed) ?? key
        let target = Locale.current.language.languageCode?.identifier ?? "en"
        var links = [
            ("Wiktionary", "https://en.wiktionary.org/wiki/\(q)"),
            ("Google Translate", "https://translate.google.com/?sl=\(language)&tl=\(target)&text=\(q)"),
            ("DeepL", "https://www.deepl.com/translator#\(language)/\(target)/\(q)"),
        ]
        if language == "ja" { links.insert(("Jisho", "https://jisho.org/search/\(q)"), at: 0) }
        if language == "zh" { links.insert(("MDBG", "https://www.mdbg.net/chinese/dictionary?wdqb=\(q)"), at: 0) }
        return links.compactMap { name, string in URL(string: string).map { (name, $0) } }
    }

    /// The meaning typed in the field, when it differs from the saved one.
    private var changedMeaning: String? {
        let typed = meaning.trimmingCharacters(in: .whitespacesAndNewlines)
        return typed == (term?.meaning ?? "") ? nil : typed
    }

    private func saveMeaning() {
        guard let changed = changedMeaning else { return }
        // A meaning on a new word starts learning it, as on the web.
        let status: TermStatus = if case .saved(let saved) = status { saved } else { .learning }
        Task { await model.save(key, status: status, meaning: changed, context: context) }
    }
}

private struct StatusButton: View {
    let label: LocalizedStringKey
    let symbol: String
    let selected: Bool
    let tint: Color
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            VStack(spacing: 4) {
                Image(systemName: symbol)
                    .font(.body.weight(.semibold))
                    .symbolVariant(selected ? .fill : .none)
                Text(label)
                    .font(.caption.weight(.medium))
                    .lineLimit(1)
                    .minimumScaleFactor(0.8)
            }
            .frame(maxWidth: .infinity)
            .padding(.vertical, 10)
            .foregroundStyle(selected ? AnyShapeStyle(.white) : AnyShapeStyle(.primary))
            .background(
                selected ? AnyShapeStyle(tint) : AnyShapeStyle(Color(.tertiarySystemFill)),
                in: RoundedRectangle(cornerRadius: 12, style: .continuous)
            )
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(selected ? .isSelected : [])
    }
}
