import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';

import { ThemeHotkey } from '@/components/theme-switcher';
import { TooltipProvider } from '@/components/ui/tooltip';
import { isLocale } from '@/lib/i18n/config';

// The server sets <html lang> on full page loads; keep it right after every
// Inertia visit too, including the same-page reload after switching languages.
router.on('success', (event) => {
    const { locale } = event.detail.page.props;
    if (isLocale(locale)) {
        document.documentElement.lang = locale;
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
