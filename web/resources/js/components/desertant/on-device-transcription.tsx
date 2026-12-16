import { usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { Field, FieldContent, FieldDescription, FieldLabel } from '@/components/ui/field';
import { Progress } from '@/components/ui/progress';
import { Switch } from '@/components/ui/switch';
import { canRunVoz, loadVoz, vozLanguages } from '@/lib/desertant';
import { useI18n } from '@/lib/i18n';

type State =
    | { step: 'idle' }
    | { step: 'downloading' | 'transcribing'; progress: number }
    | { step: 'done'; transcript: string }
    | { step: 'failed' };

/**
 * Transcribes the chosen recording in the browser with Voz, the default where
 * the browser and the language allow it, and sends the words with the upload
 * as `transcript`. Off, or where Voz can't run, the server transcribes it.
 */
export function OnDeviceTranscription({
    file,
    language,
    onBusy,
}: {
    file: File | null;
    language: string;
    onBusy: (busy: boolean) => void;
}) {
    const { t } = useI18n();
    const { desertant } = usePage().props;
    const available =
        desertant.enabled && vozLanguages.includes(language) && typeof window !== 'undefined' && canRunVoz();
    const [wanted, setWanted] = useState(true);
    const [state, setState] = useState<State>({ step: 'idle' });
    const on = available && wanted;

    useEffect(() => {
        setState({ step: 'idle' });
        if (!on || !file) {
            return;
        }
        let cancelled = false;
        const update = (next: State) => !cancelled && setState(next);

        update({ step: 'downloading', progress: 0 });
        loadVoz(desertant, (progress) => update({ step: 'downloading', progress }))
            .then((voz) => {
                update({ step: 'transcribing', progress: 0 });

                return voz.transcribe(file, { onProgress: (progress) => update({ step: 'transcribing', progress }) });
            })
            .then((result) => update({ step: 'done', transcript: JSON.stringify(result.words) }))
            .catch(() => update({ step: 'failed' }));

        return () => {
            cancelled = true;
        };
    }, [on, file, desertant]);

    const busy = state.step === 'downloading' || state.step === 'transcribing';
    useEffect(() => onBusy(busy), [busy, onBusy]);

    if (!available) {
        return null;
    }

    const copy = t.app.import.onDevice;

    return (
        <Field orientation="horizontal">
            <Switch id="on-device" checked={wanted} onCheckedChange={setWanted} />
            <FieldContent>
                <FieldLabel htmlFor="on-device">{copy.label}</FieldLabel>
                <FieldDescription>
                    {state.step === 'downloading'
                        ? copy.downloading
                        : state.step === 'transcribing'
                          ? copy.transcribing
                          : state.step === 'done'
                            ? copy.done
                            : state.step === 'failed'
                              ? copy.failed
                              : copy.hint}
                </FieldDescription>
                {busy && <Progress value={Math.round(state.progress * 100)} className="mt-1" />}
                {state.step === 'done' && <input type="hidden" name="transcript" value={state.transcript} />}
            </FieldContent>
        </Field>
    );
}
