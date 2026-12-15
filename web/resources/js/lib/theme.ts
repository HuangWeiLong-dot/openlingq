import { useEffect, useSyncExternalStore } from 'react';

/**
 * The color theme, light or dark. Without a saved choice it follows the
 * system. The choice is kept in localStorage under `theme`, and the inline
 * script in resources/views/app.html applies it before the first paint, so
 * pages never flash the wrong theme.
 */
export type Theme = 'light' | 'dark';

const STORAGE_KEY = 'theme';
let query: MediaQueryList | undefined;
/** One shared query, so its listeners can be removed again. */
const media = () => (query ??= window.matchMedia('(prefers-color-scheme: dark)'));

function saved(): Theme | null {
    try {
        const value = localStorage.getItem(STORAGE_KEY);
        return value === 'light' || value === 'dark' ? value : null;
    } catch {
        return null;
    }
}

function resolved(): Theme {
    return saved() ?? (media().matches ? 'dark' : 'light');
}

const listeners = new Set<() => void>();

function apply() {
    const theme = resolved();
    const root = document.documentElement;

    // Switch without animating every color on the page at once.
    const style = document.createElement('style');
    style.textContent = '*,*::before,*::after{transition:none!important}';
    document.head.appendChild(style);

    root.classList.toggle('dark', theme === 'dark');
    root.style.colorScheme = theme;

    void window.getComputedStyle(document.body).opacity;
    requestAnimationFrame(() => style.remove());

    listeners.forEach((listener) => listener());
}

function onStorage(event: StorageEvent) {
    if (event.key === STORAGE_KEY) {
        apply();
    }
}

/** Follows system changes and choices made in other tabs while anything listens. */
function subscribe(listener: () => void) {
    if (listeners.size === 0) {
        media().addEventListener('change', apply);
        window.addEventListener('storage', onStorage);
    }
    listeners.add(listener);

    return () => {
        listeners.delete(listener);
        if (listeners.size === 0) {
            media().removeEventListener('change', apply);
            window.removeEventListener('storage', onStorage);
        }
    };
}

export function setTheme(theme: Theme) {
    try {
        localStorage.setItem(STORAGE_KEY, theme);
    } catch {
        // Private mode: the choice lasts until the page reloads.
    }
    apply();
}

/** The theme in use, or null before hydration (when the server can't know it). */
export function useTheme(): Theme | null {
    return useSyncExternalStore(subscribe, resolved, () => null);
}

function isTypingTarget(target: EventTarget | null) {
    return (
        target instanceof HTMLElement &&
        (target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName))
    );
}

/** Press D anywhere outside a text field to switch between light and dark. */
export function useThemeHotkey() {
    useEffect(() => {
        function onKeyDown(event: KeyboardEvent) {
            if (event.defaultPrevented || event.repeat || event.metaKey || event.ctrlKey || event.altKey) {
                return;
            }
            if (event.key.toLowerCase() !== 'd' || isTypingTarget(event.target)) {
                return;
            }
            setTheme(resolved() === 'dark' ? 'light' : 'dark');
        }

        window.addEventListener('keydown', onKeyDown);

        return () => window.removeEventListener('keydown', onKeyDown);
    }, []);
}
