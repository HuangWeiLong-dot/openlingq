package i18n

import "strings"

// Question is an entry of a public page's FAQ. The page shows it, and search
// engines read the same text as structured data.
type Question struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// HomeFAQ answers what people ask before trying OpenLingQ.
func HomeFAQ(locale Locale) []Question {
	return homeFAQ[locale]
}

// LearnFAQ answers questions about learning one language, named as in
// languages.Language.NameIn.
func LearnFAQ(locale Locale, language string) []Question {
	questions := make([]Question, len(learnFAQ[locale]))
	for i, q := range learnFAQ[locale] {
		questions[i] = Question{
			Question: strings.ReplaceAll(q.Question, ":language", language),
			Answer:   strings.ReplaceAll(q.Answer, ":language", language),
		}
	}

	return questions
}

var homeFAQ = map[Locale][]Question{
	English: {
		{"Is OpenLingQ free?", "Yes. OpenLingQ is open source under the AGPL-3.0, and free to self-host with every feature. A hosted version is on the way for people who would rather not run a server."},
		{"How is it different from LingQ?", "It follows the same method: read and listen to real content, look up the words you don't know, and watch your count of known words grow. OpenLingQ is open source, runs on your own server if you like, and lets you export your words as CSV, JSON or an Anki deck."},
		{"Which languages can I learn?", "28, from Spanish, French and German to Japanese, Chinese and Thai, which are split into words even without spaces, and Arabic and Hebrew, which read right to left."},
		{"What can I read?", "Anything: text you paste, web articles, YouTube videos with their subtitles, EPUB books split into chapters, and your own recordings, transcribed into a lesson."},
		{"Does it work on my phone and offline?", "Yes. It works in your phone's browser and can be installed like an app. Lessons you've opened stay readable offline, and what you do offline is sent when you're back online. Native iOS and Android apps are on the way."},
		{"Can AI assistants use it?", "Yes. Its MCP server lets Claude and other assistants read your known words and turn any text into a lesson at your level."},
	},
	French: {
		{"OpenLingQ est-il gratuit ?", "Oui. OpenLingQ est open source, sous licence AGPL-3.0, et gratuit à auto-héberger avec toutes ses fonctionnalités. Une version hébergée arrive pour ceux qui préfèrent ne pas gérer de serveur."},
		{"Qu’est-ce qui le distingue de LingQ ?", "Il suit la même méthode : lire et écouter de vrais contenus, chercher les mots que vous ne connaissez pas et voir grandir votre nombre de mots connus. OpenLingQ est open source, tourne sur votre propre serveur si vous le voulez, et exporte vos mots en CSV, en JSON ou en paquet Anki."},
		{"Quelles langues puis-je apprendre ?", "28, de l’espagnol, de l’anglais et de l’allemand au japonais, au chinois et au thaï, découpés en mots même sans espaces, en passant par l’arabe et l’hébreu, qui se lisent de droite à gauche."},
		{"Que puis-je lire ?", "Tout : un texte que vous collez, des articles du web, des vidéos YouTube avec leurs sous-titres, des livres EPUB découpés en chapitres et vos propres enregistrements, transcrits en leçon."},
		{"Est-ce que ça marche sur mon téléphone et hors ligne ?", "Oui. Il marche dans le navigateur de votre téléphone et s’installe comme une application. Les leçons déjà ouvertes restent lisibles hors ligne, et ce que vous faites hors ligne est envoyé au retour du réseau. Des applications iOS et Android arrivent."},
		{"Les assistants IA peuvent-ils s’en servir ?", "Oui. Son serveur MCP permet à Claude et à d’autres assistants de lire vos mots connus et de transformer n’importe quel texte en leçon à votre niveau."},
	},
	Spanish: {
		{"¿OpenLingQ es gratis?", "Sí. OpenLingQ es de código abierto, con licencia AGPL-3.0, y gratis si lo alojas tú, con todas sus funciones. Una versión alojada está en camino para quien prefiera no mantener un servidor."},
		{"¿En qué se diferencia de LingQ?", "Sigue el mismo método: leer y escuchar contenido real, buscar las palabras que no conoces y ver crecer tu número de palabras conocidas. OpenLingQ es de código abierto, funciona en tu propio servidor si quieres y exporta tus palabras en CSV, JSON o como mazo de Anki."},
		{"¿Qué idiomas puedo aprender?", "28, del inglés, el francés y el alemán al japonés, el chino y el tailandés, que se dividen en palabras aunque no lleven espacios, pasando por el árabe y el hebreo, que se leen de derecha a izquierda."},
		{"¿Qué puedo leer?", "Lo que quieras: un texto que pegues, artículos de la web, vídeos de YouTube con sus subtítulos, libros EPUB divididos en capítulos y tus propias grabaciones, transcritas en una lección."},
		{"¿Funciona en el móvil y sin conexión?", "Sí. Funciona en el navegador del móvil y se instala como una aplicación. Las lecciones que ya abriste siguen disponibles sin conexión, y lo que haces sin conexión se envía al volver la red. Las aplicaciones para iOS y Android están en camino."},
		{"¿Pueden usarlo los asistentes de IA?", "Sí. Su servidor MCP permite a Claude y a otros asistentes leer tus palabras conocidas y convertir cualquier texto en una lección a tu nivel."},
	},
}

var learnFAQ = map[Locale][]Question{
	English: {
		{"Can I learn :language with OpenLingQ?", "Yes. Import :language texts, articles or videos you enjoy, and the reader splits it into words you can tap. Each word shows a dictionary definition from Wiktionary, and the words you save come back in your reviews."},
		{"Where do I find :language content to read?", "Wherever you already read and watch: paste a web article's address, a YouTube video with :language subtitles, an EPUB book, or upload a recording to have it transcribed."},
		{"How do I know I'm making progress in :language?", "Every word you finish a lesson without looking up counts as known. The dashboard shows your known words and how they grow each day."},
		{"Is it free to learn :language with OpenLingQ?", "Yes. OpenLingQ is open source and free to self-host, with every language and feature included."},
	},
	French: {
		{"Peut-on apprendre :language avec OpenLingQ ?", "Oui. Importez des contenus qui vous plaisent, et le lecteur les découpe en mots que vous pouvez toucher. Chaque mot affiche une définition du Wiktionnaire, et les mots que vous gardez reviennent dans vos révisions."},
		{"Où trouver des contenus pour apprendre :language ?", "Là où vous lisez et regardez déjà : collez l’adresse d’un article, une vidéo YouTube avec des sous-titres, un livre EPUB, ou envoyez un enregistrement pour le faire transcrire."},
		{"Comment voir mes progrès ?", "Chaque mot que vous laissez sans le chercher en terminant une leçon compte comme connu. Le tableau de bord montre vos mots connus et leur progression jour après jour."},
		{"Apprendre :language avec OpenLingQ est-il gratuit ?", "Oui. OpenLingQ est open source et gratuit à auto-héberger, avec toutes les langues et toutes les fonctionnalités."},
	},
	Spanish: {
		{"¿Puedo aprender :language con OpenLingQ?", "Sí. Importa contenido en :language que te guste, y el lector lo divide en palabras que puedes tocar. Cada palabra muestra una definición de Wiktionary, y las palabras que guardas vuelven en tus repasos."},
		{"¿Dónde encuentro contenido en :language para leer?", "Donde ya lees y miras: pega la dirección de un artículo, un vídeo de YouTube con subtítulos en :language, un libro EPUB, o sube una grabación para transcribirla."},
		{"¿Cómo sé que avanzo en :language?", "Cada palabra que dejas sin buscar al terminar una lección cuenta como conocida. El panel muestra tus palabras conocidas y cómo crecen cada día."},
		{"¿Es gratis aprender :language con OpenLingQ?", "Sí. OpenLingQ es de código abierto y gratis si lo alojas tú, con todos los idiomas y todas las funciones."},
	},
}
