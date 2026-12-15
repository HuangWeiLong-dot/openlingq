/**
 * English: the source dictionary. Every other language is typed against it
 * (Dictionary), so a key missing in fr.ts or es.ts fails the typecheck.
 * {name} placeholders are filled by format(); Plural forms by plural().
 * Messages the server writes (validation errors) live in i18n/messages.go.
 */
const en = {
    meta: {
        tagline: 'Read what you love, and pick up the language along the way.',
        description: '{name} is an open source way to learn languages from real content.',
    },
    theme: {
        label: 'Color theme',
        light: 'Light theme',
        dark: 'Dark theme',
    },
    language: {
        label: 'Language',
        choose: 'Choose a language',
        current: 'Current language: {name}',
    },
    auth: {
        continueWithGoogle: 'Continue with Google',
        or: 'or',
        name: 'Name',
        namePlaceholder: 'Ada Lovelace',
        email: 'Email',
        emailPlaceholder: 'you@example.com',
        password: 'Password',
    },
    login: {
        title: 'Welcome back',
        newHere: 'New here?',
        createAccount: 'Create an account',
        remember: 'Keep me signed in',
        submit: 'Sign in',
    },
    register: {
        title: 'Create your account',
        haveAccount: 'Already have one?',
        signIn: 'Sign in',
        passwordHint: 'At least 8 characters.',
        submit: 'Create account',
    },
    dashboard: {
        title: 'Dashboard',
        welcome: 'Welcome, {name}',
        signedInAs: 'Signed in as {email}',
        signedInWithGoogle: 'Signed in as {email} with Google',
    },
    userMenu: {
        label: 'Account menu',
        theme: 'Theme',
        language: 'Language',
        signOut: 'Sign out',
    },
};

export type Dictionary = typeof en;

export default en;
