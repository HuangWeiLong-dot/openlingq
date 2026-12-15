import SwiftUI

/// Marks a word's run so the renderer can draw its rounded highlight. The
/// position keeps neighbouring words of the same colour (Japanese has no
/// spaces between them) as separate runs.
private struct WordHighlight: TextAttribute {
    let position: Int
    let color: Color?
    let selected: Bool
}

/// Draws the reader's word highlights as rounded pills behind the text, like the web.
private struct HighlightRenderer: TextRenderer {
    /// Words written without spaces between them get a hairline gap instead, so each one stands out.
    let spaceless: Bool

    func draw(layout: Text.Layout, in context: inout GraphicsContext) {
        for line in layout {
            for run in line {
                guard let highlight = run[WordHighlight.self] else { continue }
                let rect = run.typographicBounds.rect.insetBy(dx: spaceless ? 1 : -2, dy: -1)
                let pill = RoundedRectangle(cornerRadius: 5, style: .continuous).path(in: rect)
                if highlight.selected {
                    // Inverted, like the web: a pill in the text colour.
                    context.fill(pill, with: .color(.primary))
                } else if let color = highlight.color {
                    context.fill(pill, with: .color(color))
                }
            }
        }
        for line in layout {
            for run in line {
                if run[WordHighlight.self]?.selected == true {
                    // The selected word's letters take the background colour.
                    let bounds = run.typographicBounds.rect.insetBy(dx: -4, dy: -4)
                    context.drawLayer { layer in
                        layer.draw(run)
                        layer.blendMode = .sourceAtop
                        layer.fill(Path(bounds), with: .color(Color(.systemBackground)))
                    }
                } else {
                    context.draw(run)
                }
            }
        }
    }
}

/// The lesson's sentences as flowing text, each word tappable and coloured by
/// how well it's known. Text does the line breaking, so long texts, right-to-
/// left scripts and languages without spaces all wrap naturally.
struct LessonTextView: View {
    let model: ReaderModel
    var activeSentence: Int?
    var onPlaySentence: ((Int) -> Void)?

    @ScaledMetric(relativeTo: .title3) private var lineSpacing = 9

    var body: some View {
        LazyVStack(alignment: .leading, spacing: model.timed ? 6 : 22) {
            ForEach(model.paragraphs, id: \.first) { paragraph in
                if model.timed, let index = paragraph.first {
                    timedSentence(model.sentences[index])
                } else {
                    paragraphText(paragraph)
                        .id(paragraph.first)
                }
            }
        }
        .font(.system(.title3, design: .serif))
        .environment(\.layoutDirection, model.language?.rtl == true ? .rightToLeft : .leftToRight)
    }

    private func paragraphText(_ paragraph: [Int]) -> some View {
        let text = paragraph.reduce(Text(verbatim: "")) { text, index in
            let sentence = model.sentences[index]
            let joined = text + sentenceText(sentence)
            return index == paragraph.last ? joined : joined + Text(verbatim: model.joiner)
        }
        return styled(text)
    }

    private func timedSentence(_ sentence: TokenizedSentence) -> some View {
        let active = activeSentence == sentence.index
        return HStack(alignment: .firstTextBaseline, spacing: 8) {
            if let onPlaySentence, sentence.sentence.startMs != nil {
                Button {
                    onPlaySentence(sentence.index)
                } label: {
                    Image(systemName: active ? "speaker.wave.2.fill" : "play.circle")
                        .font(.body)
                        .foregroundStyle(active ? AnyShapeStyle(.primary) : AnyShapeStyle(.tertiary))
                }
                .buttonStyle(.plain)
                .accessibilityLabel(Text("Play sentence"))
            }
            styled(sentenceText(sentence))
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(.horizontal, 8)
        .padding(.vertical, 6)
        .background {
            RoundedRectangle(cornerRadius: 10, style: .continuous)
                .fill(active ? Color.primary.opacity(0.05) : .clear)
                .stroke(active ? Color.primary.opacity(0.15) : .clear, lineWidth: 1)
        }
        .padding(.horizontal, -8)
        .id(sentence.index)
        .animation(.easeInOut(duration: 0.2), value: active)
    }

    private func styled(_ text: Text) -> some View {
        text
            .lineSpacing(lineSpacing)
            .textRenderer(HighlightRenderer(spaceless: model.language?.spaceless == true))
            .tint(.primary)
            .fixedSize(horizontal: false, vertical: true)
            .environment(\.openURL, OpenURLAction { url in
                let parts = url.pathComponents.compactMap { Int($0) }
                guard url.scheme == "olq", parts.count == 2 else { return .systemAction }
                model.select(sentence: parts[0], token: parts[1])
                return .handled
            })
    }

    private func sentenceText(_ item: TokenizedSentence) -> Text {
        item.tokens.enumerated().reduce(Text(verbatim: "")) { text, element in
            let (index, token) = element
            guard token.isWord else { return text + Text(verbatim: token.text) }

            var word = AttributedString(token.text)
            word.link = URL(string: "olq://word/\(item.index)/\(index)")
            let selected = model.selection == WordSelection(sentence: item.index, token: index)
            let highlight = WordHighlight(
                position: item.index &* 10_000 &+ index,
                color: model.status(of: token.key).highlight,
                selected: selected
            )
            return text + Text(word).customAttribute(highlight)
        }
    }
}
