import Foundation
import NaturalLanguage

/// A piece of a sentence: a word, or the spaces and punctuation between words.
struct Token: Hashable, Sendable {
    let text: String
    /// The lowercased form words are saved under; empty for non-words.
    let key: String
    let isWord: Bool
}

/// Splits text into words the way the web reader does (lib/tokenize.ts), with
/// the system's dictionary-based tokenizer so Japanese, Chinese and Thai,
/// which don't put spaces between words, split into real words.
enum Tokenizer {
    static func tokenize(_ text: String, language: String) -> [Token] {
        let tokenizer = NLTokenizer(unit: .word)
        tokenizer.string = text
        tokenizer.setLanguage(NLLanguage(rawValue: language))

        var tokens: [Token] = []
        var cursor = text.startIndex
        tokenizer.enumerateTokens(in: text.startIndex..<text.endIndex) { range, _ in
            if cursor < range.lowerBound {
                tokens.append(Token(text: String(text[cursor..<range.lowerBound]), key: "", isWord: false))
            }
            let part = String(text[range])
            let isWord = part.unicodeScalars.contains { $0.properties.isAlphabetic || $0.properties.numericType != nil }
            tokens.append(Token(text: part, key: isWord ? normalize(part) : "", isWord: isWord))
            cursor = range.upperBound
            return true
        }
        if cursor < text.endIndex {
            tokens.append(Token(text: String(text[cursor...]), key: "", isWord: false))
        }
        return tokens
    }

    /// Mirrors normalize() in tokenize.ts: no surrounding punctuation, symbols
    /// or spaces, single spaces inside, lowercased.
    static func normalize(_ text: String) -> String {
        let scalars = Array(text.unicodeScalars)
        guard let first = scalars.firstIndex(where: { !isTrimmed($0) }),
              let last = scalars.lastIndex(where: { !isTrimmed($0) })
        else { return "" }

        var result = String.UnicodeScalarView()
        var inSpace = false
        for scalar in scalars[first...last] {
            if scalar.properties.isWhitespace {
                if !inSpace { result.append(" ") }
                inSpace = true
            } else {
                result.append(scalar)
                inSpace = false
            }
        }
        return String(result).lowercased()
    }

    private static func isTrimmed(_ scalar: Unicode.Scalar) -> Bool {
        if scalar.properties.isWhitespace { return true }
        switch scalar.properties.generalCategory {
        case .connectorPunctuation, .dashPunctuation, .openPunctuation, .closePunctuation,
             .initialPunctuation, .finalPunctuation, .otherPunctuation,
             .mathSymbol, .currencySymbol, .modifierSymbol, .otherSymbol:
            return true
        default:
            return false
        }
    }
}
