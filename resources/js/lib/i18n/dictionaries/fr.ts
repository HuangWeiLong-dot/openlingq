import type { Dictionary } from './en';

const fr: Dictionary = {
    meta: {
        tagline: 'Lisez ce que vous aimez, et apprenez la langue en chemin.',
        description: '{name} est une façon open source d’apprendre les langues avec de vrais contenus.',
    },
    theme: {
        label: 'Thème de couleurs',
        light: 'Thème clair',
        dark: 'Thème sombre',
    },
    language: {
        label: 'Langue',
        choose: 'Choisir une langue',
        current: 'Langue actuelle : {name}',
    },
    auth: {
        continueWithGoogle: 'Continuer avec Google',
        or: 'ou',
        name: 'Nom',
        namePlaceholder: 'Ada Lovelace',
        email: 'E-mail',
        emailPlaceholder: 'vous@exemple.com',
        password: 'Mot de passe',
    },
    login: {
        title: 'Bon retour parmi nous',
        newHere: 'Nouveau ici ?',
        createAccount: 'Créer un compte',
        remember: 'Rester connecté',
        submit: 'Se connecter',
    },
    register: {
        title: 'Créez votre compte',
        haveAccount: 'Vous avez déjà un compte ?',
        signIn: 'Se connecter',
        passwordHint: 'Au moins 8 caractères.',
        submit: 'Créer le compte',
    },
    dashboard: {
        title: 'Tableau de bord',
        welcome: 'Bienvenue, {name}',
        signedInAs: 'Connecté en tant que {email}',
        signedInWithGoogle: 'Connecté en tant que {email} avec Google',
    },
    userMenu: {
        label: 'Menu du compte',
        theme: 'Thème',
        language: 'Langue',
        signOut: 'Se déconnecter',
    },
};

export default fr;
