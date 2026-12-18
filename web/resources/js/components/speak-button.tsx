import { Volume2Icon } from '@/components/icons';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { useSpeech } from '@/lib/speech';

/** Says a word or sentence aloud (lib/speech.ts); hidden where nothing here can say the language. */
export function SpeakButton({
    text,
    language,
    label,
    size = 'icon-xs',
}: {
    text: string;
    language: string;
    label: string;
    size?: 'icon-xs' | 'icon-sm';
}) {
    const speech = useSpeech(language);
    if (!speech.available) {
        return null;
    }
    const loading = speech.phonon && (speech.state.step === 'downloading' || speech.state.step === 'starting');

    return (
        <Button
            variant="ghost"
            size={size}
            onClick={() => void speech.speak(text)}
            aria-label={label}
            aria-busy={loading || undefined}
        >
            {loading ? <Spinner /> : <Volume2Icon />}
        </Button>
    );
}
