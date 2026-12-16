import { usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { Button } from '@/components/ui/button';
import { useI18n, useLanguageName } from '@/lib/i18n';
import { loadTongue } from '@/lib/desertant';

/**
 * Offers the language Tongue reads in a pasted text, when it's confident and
 * differs from the one picked. Runs on the device, a few microseconds a text.
 */
export function LanguageHint({
    sample,
    language,
    onUse,
}: {
    sample: string;
    language: string;
    onUse: (code: string) => void;
}) {
    const { t } = useI18n();
    const { desertant, languages } = usePage().props;
    const languageName = useLanguageName();
    const [detected, setDetected] = useState<string | null>(null);

    useEffect(() => {
        const text = sample.trim().slice(0, 2000);
        if (!desertant.enabled || text.length < 20) {
            setDetected(null);
            return;
        }
        let cancelled = false;
        const timer = setTimeout(() => {
            loadTongue(desertant)
                .then((tongue) => {
                    const detection = tongue.detect(text);
                    const sure = detection.reliability === 'confident' || detection.reliability === 'likely';
                    if (!cancelled) {
                        setDetected(sure && !detection.isTooCloseToCall ? detection.language : null);
                    }
                })
                .catch(() => !cancelled && setDetected(null));
        }, 300);

        return () => {
            cancelled = true;
            clearTimeout(timer);
        };
    }, [sample, desertant]);

    const match = languages.find((l) => l.code === detected);
    if (!match || match.code === language) {
        return null;
    }

    return (
        <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            {t.app.import.detected.replace('{language}', languageName(match.code, match.name))}
            <Button type="button" variant="outline" size="xs" onClick={() => onUse(match.code)}>
                {t.app.import.useDetected}
            </Button>
        </p>
    );
}
