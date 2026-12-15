import Foundation
import Testing
@testable import OpenLingQ

struct SentenceMiningTests {
    private func sentence(_ id: Int, _ text: String, phrase: String) -> MinedSentence {
        MinedSentence(id: id, text: text, phrase: phrase)
    }

    private func card(reps: Int?, sentences: [MinedSentence]?) -> Term {
        Term(id: 1, language: "es", text: "zorro", status: .learning, srsReps: reps, sentences: sentences)
    }

    @Test func aCardWithoutSentencesHasNoCloze() {
        #expect(card(reps: 3, sentences: nil).clozeSentence == nil)
        #expect(card(reps: 3, sentences: []).clozeSentence == nil)
    }

    @Test func eachReviewTakesTheNextSentenceById() {
        let sentences = [sentence(9, "C", phrase: "C"), sentence(2, "A", phrase: "A"), sentence(5, "B", phrase: "B")]
        #expect(card(reps: nil, sentences: sentences).clozeSentence?.id == 2)
        #expect(card(reps: 0, sentences: sentences).clozeSentence?.id == 2)
        #expect(card(reps: 1, sentences: sentences).clozeSentence?.id == 5)
        #expect(card(reps: 2, sentences: sentences).clozeSentence?.id == 9)
        #expect(card(reps: 4, sentences: sentences).clozeSentence?.id == 5)
    }

    @Test func blanksThePhrase() {
        let mined = sentence(1, "Un zorro, hambriento, caminaba.", phrase: "zorro, hambriento")
        #expect(mined.phraseRange != nil)
        #expect(mined.blanked(with: "___") == "Un ___, caminaba.")
    }

    @Test func leavesTheSentenceWhenThePhraseIsMissing() {
        let mined = sentence(1, "Un zorro caminaba.", phrase: "Zorro")
        #expect(mined.phraseRange == nil)
        #expect(mined.blanked(with: "___") == "Un zorro caminaba.")
        #expect(sentence(2, "Un zorro.", phrase: "").blanked(with: "___") == "Un zorro.")
    }

    @Test func decodesReviewCardsWithSentences() throws {
        let json = """
        {"cards":[{"id":4,"language":"es","text":"zorro","status":"learning","srs_reps":1,
          "sentences":[{"id":7,"term_id":4,"text":"Un zorro caminaba.","phrase":"zorro","translation":null,"own":false,
            "created_at":"2026-12-15T11:04:36.319104Z","updated_at":"2026-12-15T11:04:36.319104Z"}]},
          {"id":5,"language":"es","text":"tarde","status":"learning","srs_reps":0}]}
        """
        let session = try JSON.decoder.decode(ReviewSession.self, from: Data(json.utf8))
        #expect(session.cards[0].clozeSentence?.phrase == "zorro")
        #expect(session.cards[0].sentences?.first?.translation == nil)
        #expect(session.cards[1].sentences == nil)
    }
}
