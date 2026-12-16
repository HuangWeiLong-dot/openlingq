import { Form, usePage } from '@inertiajs/react';
import { BookIcon, FileTextIcon, HeadphonesIcon, NewspaperIcon, YoutubeIcon } from '@/components/icons';
import { useCallback, useState, type ReactNode } from 'react';

import { LanguageHint } from '@/components/desertant/language-hint';
import { OnDeviceTranscription } from '@/components/desertant/on-device-transcription';

import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { InsetCard } from '@/components/ui/inset-card';
import { Input } from '@/components/ui/input';
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select';
import { Spinner } from '@/components/ui/spinner';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Textarea } from '@/components/ui/textarea';
import AppLayout from '@/layouts/app-layout';
import { useI18n, useLanguageName } from '@/lib/i18n';

type Source = 'text' | 'article' | 'youtube' | 'book' | 'audio';

const sources: { value: Source; icon: typeof FileTextIcon }[] = [
    { value: 'text', icon: FileTextIcon },
    { value: 'article', icon: NewspaperIcon },
    { value: 'youtube', icon: YoutubeIcon },
    { value: 'book', icon: BookIcon },
    { value: 'audio', icon: HeadphonesIcon },
];

export default function Create() {
    const { t } = useI18n();
    const initial =
        (typeof window !== 'undefined' && (new URLSearchParams(window.location.search).get('from') as Source)) ||
        'text';

    return (
        <AppLayout title={t.app.import.title}>
            <Tabs
                defaultValue={sources.some((s) => s.value === initial) ? initial : 'text'}
                className="mx-auto w-full max-w-2xl gap-4"
            >
                <TabsList className="w-full group-data-horizontal/tabs:h-auto sm:group-data-horizontal/tabs:h-8">
                    {sources.map(({ value, icon: Icon }) => (
                        <TabsTrigger
                            key={value}
                            value={value}
                            className="flex-col gap-0.5 py-1.5 text-xs sm:flex-row sm:gap-1.5 sm:py-0.5 sm:text-sm"
                        >
                            <Icon />
                            {t.app.import.sources[value].tab}
                        </TabsTrigger>
                    ))}
                </TabsList>

                <TabsContent value="text">
                    <ImportForm source="text" action="/lessons">
                        {(errors, form) => (
                            <>
                                <Field data-invalid={!!errors.title}>
                                    <FieldLabel htmlFor="title">{t.app.import.titleLabel}</FieldLabel>
                                    <Input
                                        id="title"
                                        name="title"
                                        required
                                        placeholder={t.app.import.titlePlaceholder}
                                        maxLength={255}
                                        aria-invalid={!!errors.title}
                                    />
                                    <FieldError>{errors.title}</FieldError>
                                </Field>
                                <Field data-invalid={!!errors.text}>
                                    <FieldLabel htmlFor="text">{t.app.import.textLabel}</FieldLabel>
                                    <Textarea
                                        id="text"
                                        name="text"
                                        required
                                        placeholder={t.app.import.textPlaceholder}
                                        rows={12}
                                        className="min-h-64 font-serif"
                                        aria-invalid={!!errors.text}
                                        onChange={(e) => form.setSample(e.target.value)}
                                    />
                                    <FieldDescription>{t.app.import.textHint}</FieldDescription>
                                    <FieldError>{errors.text}</FieldError>
                                </Field>
                            </>
                        )}
                    </ImportForm>
                </TabsContent>

                <TabsContent value="article">
                    <ImportForm source="article" action="/imports/articles">
                        {(errors) => (
                            <Field data-invalid={!!errors.url}>
                                <FieldLabel htmlFor="article-url">{t.app.import.urlLabel}</FieldLabel>
                                <Input
                                    id="article-url"
                                    name="url"
                                    type="url"
                                    required
                                    placeholder="https://elpais.com/…"
                                    aria-invalid={!!errors.url}
                                />
                                <FieldError>{errors.url}</FieldError>
                            </Field>
                        )}
                    </ImportForm>
                </TabsContent>

                <TabsContent value="youtube">
                    <ImportForm source="youtube" action="/imports/videos">
                        {(errors) => (
                            <Field data-invalid={!!errors.url}>
                                <FieldLabel htmlFor="video-url">{t.app.import.videoLabel}</FieldLabel>
                                <Input
                                    id="video-url"
                                    name="url"
                                    type="url"
                                    required
                                    placeholder="https://www.youtube.com/watch?v=…"
                                    aria-invalid={!!errors.url}
                                />
                                <FieldError>{errors.url}</FieldError>
                            </Field>
                        )}
                    </ImportForm>
                </TabsContent>

                <TabsContent value="book">
                    <ImportForm source="book" action="/imports/books">
                        {(errors) => (
                            <Field data-invalid={!!errors.book}>
                                <FieldLabel htmlFor="book">{t.app.import.bookLabel}</FieldLabel>
                                <Input
                                    id="book"
                                    name="book"
                                    type="file"
                                    required
                                    accept=".epub,application/epub+zip"
                                    aria-invalid={!!errors.book}
                                />
                                <FieldDescription>{t.app.import.bookHint}</FieldDescription>
                                <FieldError>{errors.book}</FieldError>
                            </Field>
                        )}
                    </ImportForm>
                </TabsContent>

                <TabsContent value="audio">
                    <ImportForm source="audio" action="/imports/audio">
                        {(errors, form) => (
                            <>
                                <Field data-invalid={!!errors.title}>
                                    <FieldLabel htmlFor="audio-title">{t.app.import.titleLabel}</FieldLabel>
                                    <Input
                                        id="audio-title"
                                        name="title"
                                        required
                                        placeholder={t.app.import.audioTitlePlaceholder}
                                        maxLength={255}
                                        aria-invalid={!!errors.title}
                                    />
                                    <FieldError>{errors.title}</FieldError>
                                </Field>
                                <Field data-invalid={!!errors.audio}>
                                    <FieldLabel htmlFor="audio">{t.app.import.audioLabel}</FieldLabel>
                                    <Input
                                        id="audio"
                                        name="audio"
                                        type="file"
                                        required
                                        accept="audio/*,.mp3,.m4a,.ogg,.opus,.wav,.webm"
                                        aria-invalid={!!errors.audio}
                                        onChange={(e) => form.setFile(e.target.files?.[0] ?? null)}
                                    />
                                    <FieldDescription>{t.app.import.audioHint}</FieldDescription>
                                    <FieldError>{errors.audio}</FieldError>
                                </Field>
                            </>
                        )}
                    </ImportForm>
                </TabsContent>
            </Tabs>
        </AppLayout>
    );
}

/** What a tab's fields tell the form: the text to read its language from, the recording to transcribe. */
interface FormState {
    setSample: (text: string) => void;
    setFile: (file: File | null) => void;
}

function ImportForm({
    source,
    action,
    children,
}: {
    source: Source;
    action: string;
    children: (errors: Record<string, string>, form: FormState) => ReactNode;
}) {
    const { t } = useI18n();
    const { auth, languages } = usePage().props;
    const languageName = useLanguageName();
    const copy = t.app.import.sources[source];
    const [language, setLanguage] = useState(auth.user?.study_language ?? '');
    const [sample, setSample] = useState('');
    const [file, setFile] = useState<File | null>(null);
    const [busy, setBusy] = useState(false);
    const onBusy = useCallback((value: boolean) => setBusy(value), []);

    return (
        <Form action={action} method="post">
            {({ errors, processing, progress }) => (
                <InsetCard
                    title={copy.title}
                    description={copy.description}
                    footer={
                        <>
                            <span>{progress ? `${Math.round(progress.percentage ?? 0)}%` : copy.footer}</span>
                            <Button type="submit" size="sm" disabled={processing || busy}>
                                {processing && <Spinner data-icon="inline-start" />}
                                {copy.submit}
                            </Button>
                        </>
                    }
                >
                    <FieldGroup>
                        {children(errors, { setSample, setFile })}
                        <Field data-invalid={!!errors.language}>
                            <FieldLabel htmlFor={`${source}-language`}>{t.app.import.languageLabel}</FieldLabel>
                            <NativeSelect
                                id={`${source}-language`}
                                name="language"
                                value={language}
                                onChange={(e) => setLanguage(e.target.value)}
                            >
                                {languages.map((language) => (
                                    <NativeSelectOption key={language.code} value={language.code}>
                                        {languageName(language.code, language.name)}
                                    </NativeSelectOption>
                                ))}
                            </NativeSelect>
                            <LanguageHint sample={sample} language={language} onUse={setLanguage} />
                            <FieldError>{errors.language}</FieldError>
                        </Field>
                        {source === 'audio' && (
                            <OnDeviceTranscription file={file} language={language} onBusy={onBusy} />
                        )}
                    </FieldGroup>
                </InsetCard>
            )}
        </Form>
    );
}
