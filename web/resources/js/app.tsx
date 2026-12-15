import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';

import { ThemeHotkey } from '@/components/theme-switcher';
import { TooltipProvider } from '@/components/ui/tooltip';
import { clearQueue } from '@/lib/api';
import { isLocale } from '@/lib/i18n/config';

// The server sets <html lang> on full page loads; keep it right after every
// Inertia visit too, including the same-page reload after switching languages.
router.on('success', (event) => {
    const { locale } = event.detail.page.props;
    if (isLocale(locale)) {
        document.documentElement.lang = locale;
    }
});

// Offline reading (public/sw.js). Only in production builds, so the dev
// server's hot reload is never served from a cache.
if (import.meta.env.PROD && 'serviceWorker' in navigator) {
    window.addEventListener('load', () => void navigator.serviceWorker.register('/sw.js'));
}

// Signing out drops the pages kept for offline reading and the changes still
// waiting to be sent, so the next person to sign in gets neither.
router.on('before', (event) => {
    if (event.detail.visit.url.pathname === '/logout') {
        clearQueue();
        navigator.serviceWorker?.controller?.postMessage('sign-out');
    }
});

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    withApp: (app) => (
        <TooltipProvider>
            <ThemeHotkey />
            {app}
        </TooltipProvider>
    ),
});
