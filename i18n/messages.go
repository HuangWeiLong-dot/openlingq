package i18n

// Messages holds every message the server writes in the visitor's language.
// English (en) is the source; each other language fills every field, which
// TestEveryLanguageHasEveryMessage checks.
type Messages struct {
	NameRequired     string
	NameTooLong      string
	EmailRequired    string
	EmailInvalid     string
	EmailTooLong     string
	EmailTaken       string
	PasswordRequired string
	// PasswordTooShort may use :min, the minimum length.
	PasswordTooShort string
	PasswordTooLong  string

	Credentials        string
	TooManyAttempts    string
	SocialEmailMissing string
	RegistrationClosed string

	TitleRequired      string
	TitleTooLong       string
	TextRequired       string
	TextTooLong        string
	LanguageRequired   string
	URLInvalid         string
	YouTubeInvalid     string
	BookRequired       string
	BookInvalid        string
	AudioRequired      string
	AudioInvalid       string
	TokenNameRequired  string
	BillingUnavailable string
}

var en = Messages{
	NameRequired:     "Please enter your name.",
	NameTooLong:      "Your name must be at most 255 characters.",
	EmailRequired:    "Please enter your email address.",
	EmailInvalid:     "Please enter a valid email address.",
	EmailTooLong:     "Your email address must be at most 255 characters.",
	EmailTaken:       "An account already uses this email address.",
	PasswordRequired: "Please enter your password.",
	PasswordTooShort: "Your password must be at least :min characters.",
	PasswordTooLong:  "Your password is too long.",

	Credentials:        "This email and password don't match an account.",
	TooManyAttempts:    "Too many sign-in attempts. Please try again in a minute.",
	SocialEmailMissing: "We couldn't confirm your email address with that account.",
	RegistrationClosed: "Sign-ups are closed on this server. Ask its administrator for an account.",

	TitleRequired:      "Please give the lesson a title.",
	TitleTooLong:       "The title must be at most 255 characters.",
	TextRequired:       "Please paste the text you'd like to read.",
	TextTooLong:        "This text is too long for one lesson. Split it into a few.",
	LanguageRequired:   "Please choose a language.",
	URLInvalid:         "Please enter a web address starting with http:// or https://.",
	YouTubeInvalid:     "Please enter a YouTube video link.",
	BookRequired:       "Please choose an EPUB file.",
	BookInvalid:        "This file isn't an EPUB book.",
	AudioRequired:      "Please choose an audio file.",
	AudioInvalid:       "This file must be an audio recording of at most 100 MB.",
	TokenNameRequired:  "Please name the token, so you know where it's used.",
	BillingUnavailable: "We couldn't reach Stripe. Please try again in a moment.",
}

var fr = Messages{
	NameRequired:     "Veuillez saisir votre nom.",
	NameTooLong:      "Votre nom doit comporter au plus 255 caractères.",
	EmailRequired:    "Veuillez saisir votre adresse électronique.",
	EmailInvalid:     "Veuillez saisir une adresse électronique valide.",
	EmailTooLong:     "Votre adresse électronique doit comporter au plus 255 caractères.",
	EmailTaken:       "Un compte utilise déjà cette adresse électronique.",
	PasswordRequired: "Veuillez saisir votre mot de passe.",
	PasswordTooShort: "Votre mot de passe doit comporter au moins :min caractères.",
	PasswordTooLong:  "Votre mot de passe est trop long.",

	Credentials:        "Cette adresse électronique et ce mot de passe ne correspondent à aucun compte.",
	TooManyAttempts:    "Trop de tentatives de connexion. Réessayez dans une minute.",
	SocialEmailMissing: "Nous n’avons pas pu confirmer votre adresse électronique avec ce compte.",
	RegistrationClosed: "Les inscriptions sont fermées sur ce serveur. Demandez un compte à son administrateur.",

	TitleRequired:      "Veuillez donner un titre à la leçon.",
	TitleTooLong:       "Le titre doit comporter au plus 255 caractères.",
	TextRequired:       "Veuillez coller le texte que vous voulez lire.",
	TextTooLong:        "Ce texte est trop long pour une seule leçon. Découpez-le en plusieurs.",
	LanguageRequired:   "Veuillez choisir une langue.",
	URLInvalid:         "Veuillez saisir une adresse web commençant par http:// ou https://.",
	YouTubeInvalid:     "Veuillez saisir le lien d’une vidéo YouTube.",
	BookRequired:       "Veuillez choisir un fichier EPUB.",
	BookInvalid:        "Ce fichier n’est pas un livre EPUB.",
	AudioRequired:      "Veuillez choisir un fichier audio.",
	AudioInvalid:       "Ce fichier doit être un enregistrement audio de 100 Mo au plus.",
	TokenNameRequired:  "Veuillez nommer le jeton, pour savoir où il sert.",
	BillingUnavailable: "Impossible de joindre Stripe. Réessayez dans un instant.",
}

var es = Messages{
	NameRequired:     "Introduce tu nombre.",
	NameTooLong:      "Tu nombre debe tener como máximo 255 caracteres.",
	EmailRequired:    "Introduce tu correo electrónico.",
	EmailInvalid:     "Introduce un correo electrónico válido.",
	EmailTooLong:     "Tu correo electrónico debe tener como máximo 255 caracteres.",
	EmailTaken:       "Ya hay una cuenta con este correo electrónico.",
	PasswordRequired: "Introduce tu contraseña.",
	PasswordTooShort: "Tu contraseña debe tener al menos :min caracteres.",
	PasswordTooLong:  "Tu contraseña es demasiado larga.",

	Credentials:        "Este correo y esta contraseña no coinciden con ninguna cuenta.",
	TooManyAttempts:    "Demasiados intentos de inicio de sesión. Vuelve a intentarlo en un minuto.",
	SocialEmailMissing: "No hemos podido confirmar tu correo electrónico con esa cuenta.",
	RegistrationClosed: "El registro está cerrado en este servidor. Pide una cuenta a su administrador.",

	TitleRequired:      "Ponle un título a la lección.",
	TitleTooLong:       "El título debe tener como máximo 255 caracteres.",
	TextRequired:       "Pega el texto que quieres leer.",
	TextTooLong:        "Este texto es demasiado largo para una lección. Divídelo en varias.",
	LanguageRequired:   "Elige un idioma.",
	URLInvalid:         "Introduce una dirección web que empiece por http:// o https://.",
	YouTubeInvalid:     "Introduce el enlace de un vídeo de YouTube.",
	BookRequired:       "Elige un archivo EPUB.",
	BookInvalid:        "Este archivo no es un libro EPUB.",
	AudioRequired:      "Elige un archivo de audio.",
	AudioInvalid:       "Este archivo debe ser una grabación de audio de 100 MB como máximo.",
	TokenNameRequired:  "Ponle un nombre al token, para saber dónde se usa.",
	BillingUnavailable: "No hemos podido contactar con Stripe. Inténtalo de nuevo en un momento.",
}
