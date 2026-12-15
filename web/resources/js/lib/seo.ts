import { usePage } from '@inertiajs/react';

/**
 * Public pages (home, pricing, the language pages and the docs) have an
 * address per language: /pricing, /fr/pricing, /es/pricing. Links between
 * them keep the page's language, so search engines find every version.
 */
export function localize(prefix: string, path: string): string {
    if (!prefix || !isPublic(path)) {
        return path;
    }
    if (path === '/') {
        return prefix;
    }
    if (path.startsWith('/#')) {
        return prefix + path.slice(1);
    }

    return prefix + path;
}

function isPublic(path: string): boolean {
    return path === '/' || path.startsWith('/#') || /^\/(?:pricing|learn|docs)(?:[/#?]|$)/.test(path);
}

/** Builds links in the current public page's language; other pages keep their paths. */
export function useLocalePath(): (path: string) => string {
    const prefix = usePage().props.seo?.prefix ?? '';

    return (path) => localize(prefix, path);
}

/** Language names start lowercase in French and Spanish ("japonais"); lists show them capitalized. */
export function capitalize(name: string, tag: string): string {
    return name.charAt(0).toLocaleUpperCase(tag) + name.slice(1);
}
