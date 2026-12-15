import { useEffect, useState } from 'react';

import { InsetCard } from '@/components/ui/inset-card';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';

const sentence = 'Leer lo que te gusta es la mejor forma de aprender un idioma.'.split(' ');
const fresh = ['Leer', 'gusta', 'mejor', 'forma', 'aprender', 'idioma.'];
const steps = fresh.flatMap((word) => [`${word}:learning`, `${word}:known`]);

/**
 * A looping demo of the reader: new words (blue) become learning (yellow),
 * then known, while the known-word count goes up.
 */
export function ReaderPreview() {
    const { t, number } = useI18n();
    const [step, setStep] = useState(0);

    useEffect(() => {
        const timer = window.setInterval(() => setStep((s) => (s + 1) % (steps.length + 4)), 700);

        return () => window.clearInterval(timer);
    }, []);

    const status = new Map<string, string>(fresh.map((word) => [word, 'new']));
    for (const change of steps.slice(0, step)) {
        const [word, next] = change.split(':');
        status.set(word, next);
    }
    const known = 1204 + [...status.values()].filter((s) => s === 'known').length;

    return (
        <InsetCard
            title={t.preview.title}
            description={t.preview.language}
            className="w-full max-w-lg"
            footer={
                <>
                    <span>{t.preview.knownWords}</span>
                    <span className="font-mono text-sm font-semibold text-foreground tabular-nums">
                        {number(known)}
                    </span>
                </>
            }
        >
            <p lang="es" className="flex flex-wrap gap-x-1.5 gap-y-2 text-2xl leading-snug font-medium">
                {sentence.map((word) => (
                    <span
                        key={word}
                        className={cn(
                            'rounded-md px-1 transition-colors duration-500',
                            status.get(word) === 'new' && 'bg-sky-500/25',
                            status.get(word) === 'learning' && 'bg-amber-400/35',
                        )}
                    >
                        {word}
                    </span>
                ))}
            </p>
        </InsetCard>
    );
}
