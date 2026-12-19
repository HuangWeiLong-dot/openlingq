import { useI18n } from '@/lib/i18n';
import type { Locale } from '@/lib/i18n/config';

/** The documentation's own interface strings, kept apart from the app's dictionaries. */
const en = {
    docs: 'Documentation',
    search: 'Search',
    searchPlaceholder: 'Search the documentation…',
    searchLoading: 'Loading the index…',
    noResults: 'No results.',
    onThisPage: 'On this page',
    menu: 'Menu',
    overview: 'Overview',
    copyMarkdown: 'Copy as Markdown',
    copied: 'Copied',
    copy: 'Copy',
    openIn: 'Open in…',
    openInClaude: 'Open in Claude',
    openInChatGPT: 'Open in ChatGPT',
    viewMarkdown: 'View as Markdown',
    editOnGitHub: 'Edit on GitHub',
    askAbout: 'Read :url and answer my questions about it.',
    previous: 'Previous',
    next: 'Next',
    notTranslated: 'This page is not translated yet, so it is shown in English.',
    required: 'Required',
    defaultValue: 'Default',
    loading: 'Loading…',
};

type Strings = typeof en;

const fr: Strings = {
    docs: 'Documentation',
    search: 'Rechercher',
    searchPlaceholder: 'Rechercher dans la documentation…',
    searchLoading: 'Chargement de l’index…',
    noResults: 'Aucun résultat.',
    onThisPage: 'Sur cette page',
    menu: 'Menu',
    overview: 'Vue d’ensemble',
    copyMarkdown: 'Copier en Markdown',
    copied: 'Copié',
    copy: 'Copier',
    openIn: 'Ouvrir dans…',
    openInClaude: 'Ouvrir dans Claude',
    openInChatGPT: 'Ouvrir dans ChatGPT',
    viewMarkdown: 'Voir le Markdown',
    editOnGitHub: 'Modifier sur GitHub',
    askAbout: 'Lis :url et réponds à mes questions à son sujet.',
    previous: 'Précédent',
    next: 'Suivant',
    notTranslated: 'Cette page n’est pas encore traduite : elle s’affiche en anglais.',
    required: 'Obligatoire',
    defaultValue: 'Par défaut',
    loading: 'Chargement…',
};

const es: Strings = {
    docs: 'Documentación',
    search: 'Buscar',
    searchPlaceholder: 'Buscar en la documentación…',
    searchLoading: 'Cargando el índice…',
    noResults: 'Sin resultados.',
    onThisPage: 'En esta página',
    menu: 'Menú',
    overview: 'Descripción general',
    copyMarkdown: 'Copiar como Markdown',
    copied: 'Copiado',
    copy: 'Copiar',
    openIn: 'Abrir en…',
    openInClaude: 'Abrir en Claude',
    openInChatGPT: 'Abrir en ChatGPT',
    viewMarkdown: 'Ver como Markdown',
    editOnGitHub: 'Editar en GitHub',
    askAbout: 'Lee :url y responde a mis preguntas sobre ella.',
    previous: 'Anterior',
    next: 'Siguiente',
    notTranslated: 'Esta página aún no está traducida, así que se muestra en inglés.',
    required: 'Obligatorio',
    defaultValue: 'Por defecto',
    loading: 'Cargando…',
};

const STRINGS: Record<Locale, Strings> = { en, fr, es };

export function useDocsStrings(): Strings {
    return STRINGS[useI18n().locale];
}

/** The docs link's label in the site's navigation, in any language. */
export const DOCS_LABEL = en.docs;
