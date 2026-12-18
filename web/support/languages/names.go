package languages

// Names in the interface languages other than English, for the public pages
// about each language. French names carry their article ("l’arabe", "le
// chinois"), since French sentences always use one.
var names = map[string]map[string]string{
	"fr": {
		"ar": "l’arabe", "zh": "le chinois", "cs": "le tchèque", "da": "le danois", "nl": "le néerlandais",
		"en": "l’anglais", "fi": "le finnois", "fr": "le français", "de": "l’allemand", "el": "le grec",
		"he": "l’hébreu", "hi": "l’hindi", "id": "l’indonésien", "it": "l’italien", "ja": "le japonais",
		"ko": "le coréen", "la": "le latin", "no": "le norvégien", "pl": "le polonais", "pt": "le portugais", "ro": "le roumain",
		"ru": "le russe", "es": "l’espagnol", "sv": "le suédois", "th": "le thaï", "tr": "le turc",
		"uk": "l’ukrainien", "vi": "le vietnamien",
	},
	"es": {
		"ar": "árabe", "zh": "chino", "cs": "checo", "da": "danés", "nl": "neerlandés",
		"en": "inglés", "fi": "finés", "fr": "francés", "de": "alemán", "el": "griego",
		"he": "hebreo", "hi": "hindi", "id": "indonesio", "it": "italiano", "ja": "japonés",
		"ko": "coreano", "la": "latín", "no": "noruego", "pl": "polaco", "pt": "portugués", "ro": "rumano",
		"ru": "ruso", "es": "español", "sv": "sueco", "th": "tailandés", "tr": "turco",
		"uk": "ucraniano", "vi": "vietnamita",
	},
}

// NameIn is the language's name in an interface language (en, fr or es).
func (l Language) NameIn(locale string) string {
	if name, ok := names[locale][l.Code]; ok {
		return name
	}

	return l.Name
}
