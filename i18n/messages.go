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
}

var fr = Messages{
	NameRequired:     "Veuillez saisir votre nom.",
	NameTooLong:      "Votre nom doit comporter au plus 255 caractères.",
	EmailRequired:    "Veuillez saisir votre adresse e-mail.",
	EmailInvalid:     "Veuillez saisir une adresse e-mail valide.",
	EmailTooLong:     "Votre adresse e-mail doit comporter au plus 255 caractères.",
	EmailTaken:       "Un compte utilise déjà cette adresse e-mail.",
	PasswordRequired: "Veuillez saisir votre mot de passe.",
	PasswordTooShort: "Votre mot de passe doit comporter au moins :min caractères.",
	PasswordTooLong:  "Votre mot de passe est trop long.",

	Credentials:        "Cette adresse e-mail et ce mot de passe ne correspondent à aucun compte.",
	TooManyAttempts:    "Trop de tentatives de connexion. Réessayez dans une minute.",
	SocialEmailMissing: "Nous n’avons pas pu confirmer votre adresse e-mail avec ce compte.",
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
}
