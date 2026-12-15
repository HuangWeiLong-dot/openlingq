import Testing
@testable import OpenLingQ

struct TokenizerTests {
    @Test(arguments: [
        ("«Hola»,", "hola"),
        ("  ¿Qué?  ", "qué"),
        ("Peut-être !", "peut-être"),
        ("aujourd’hui", "aujourd’hui"),
        ("New   York", "new york"),
        ("「東京」。", "東京"),
        ("$100", "100"),
        ("...", ""),
    ])
    func normalizesLikeTheWeb(input: String, expected: String) {
        #expect(Tokenizer.normalize(input) == expected)
    }

    @Test func keepsEveryCharacter() {
        let text = "«No importa», dijo al fin mientras se alejaba."
        let tokens = Tokenizer.tokenize(text, language: "es")
        #expect(tokens.map(\.text).joined() == text)
    }

    @Test func splitsSpanishWords() {
        let tokens = Tokenizer.tokenize("¿Qué pasaría si detonásemos una bomba?", language: "es")
        #expect(tokens.filter(\.isWord).map(\.key) == ["qué", "pasaría", "si", "detonásemos", "una", "bomba"])
        #expect(tokens.first?.isWord == false)
    }

    @Test func keepsFrenchElisionsAndSplitsPunctuation() {
        let tokens = Tokenizer.tokenize("L'homme a dit : « Aujourd’hui ! »", language: "fr")
        let words = tokens.filter(\.isWord).map(\.key)
        #expect(words == ["l'homme", "a", "dit", "aujourd’hui"])
        #expect(!tokens.contains { $0.isWord && $0.text.contains("«") })
    }

    @Test func splitsJapaneseWithoutSpaces() {
        let text = "私は東京に住んでいます。"
        let tokens = Tokenizer.tokenize(text, language: "ja")
        let words = tokens.filter(\.isWord).map(\.key)
        #expect(words.contains("東京"))
        #expect(words.count > 3)
        #expect(tokens.last?.text == "。")
        #expect(tokens.last?.isWord == false)
        #expect(tokens.map(\.text).joined() == text)
    }

    @Test func countsNumbersAsWords() {
        let tokens = Tokenizer.tokenize("En 2024 llegaron", language: "es")
        #expect(tokens.filter(\.isWord).map(\.key) == ["en", "2024", "llegaron"])
    }

    @Test func treatsArabicAsWords() {
        let tokens = Tokenizer.tokenize("ذهب الولد إلى المدرسة.", language: "ar")
        #expect(tokens.filter(\.isWord).count == 4)
    }
}
