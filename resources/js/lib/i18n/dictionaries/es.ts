import type { Dictionary } from './en';

const es: Dictionary = {
    meta: {
        tagline: 'Lee lo que te gusta y aprende el idioma por el camino.',
        description: '{name} es una forma de código abierto de aprender idiomas con contenido real.',
    },
    theme: {
        label: 'Tema de color',
        light: 'Tema claro',
        dark: 'Tema oscuro',
    },
    language: {
        label: 'Idioma',
        choose: 'Elige un idioma',
        current: 'Idioma actual: {name}',
    },
    auth: {
        continueWithGoogle: 'Continuar con Google',
        or: 'o',
        name: 'Nombre',
        namePlaceholder: 'Ada Lovelace',
        email: 'Correo electrónico',
        emailPlaceholder: 'tu@ejemplo.com',
        password: 'Contraseña',
    },
    login: {
        title: 'Hola de nuevo',
        newHere: '¿Eres nuevo?',
        createAccount: 'Crea una cuenta',
        remember: 'Mantener la sesión iniciada',
        submit: 'Iniciar sesión',
    },
    register: {
        title: 'Crea tu cuenta',
        haveAccount: '¿Ya tienes una?',
        signIn: 'Inicia sesión',
        passwordHint: 'Al menos 8 caracteres.',
        submit: 'Crear cuenta',
    },
    dashboard: {
        title: 'Panel',
        welcome: 'Hola, {name}',
        signedInAs: 'Sesión iniciada como {email}',
        signedInWithGoogle: 'Sesión iniciada como {email} con Google',
    },
    userMenu: {
        label: 'Menú de la cuenta',
        theme: 'Tema',
        language: 'Idioma',
        signOut: 'Cerrar sesión',
    },
};

export default es;
