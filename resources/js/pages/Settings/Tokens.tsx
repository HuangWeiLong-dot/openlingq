import { Form, router, usePage } from '@inertiajs/react';
import { CheckIcon, KeyIcon, Trash2Icon } from '@/components/icons';

import { CodeBlock } from '@/components/code-block';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { InsetCard } from '@/components/ui/inset-card';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';

interface Token {
    id: number;
    name: string;
    last_used_at: string | null;
    created_at: string;
}

export default function Tokens({ tokens, endpoint }: { tokens: Token[]; endpoint: string }) {
    const { t, date } = useI18n();
    const { flash } = usePage();
    const token = typeof flash.token === 'string' ? flash.token : null;
    const shown = token ?? 'olq_…';

    return (
        <AppLayout title={t.app.nav.assistants}>
            <div className="mx-auto grid w-full max-w-3xl gap-4">
                {token && (
                    <Alert>
                        <CheckIcon />
                        <AlertTitle>{t.app.tokens.created}</AlertTitle>
                        <AlertDescription className="flex w-full flex-col gap-2">
                            {t.app.tokens.createdHint}
                            <CodeBlock code={token} lang="shellscript" />
                        </AlertDescription>
                    </Alert>
                )}

                <InsetCard title={t.app.tokens.connectTitle} description={t.app.tokens.connectHint}>
                    <span className="text-xs font-medium text-muted-foreground">Claude Code</span>
                    <CodeBlock
                        lang="shellscript"
                        code={`claude mcp add --transport http openlingq ${endpoint} --header "Authorization: Bearer ${shown}"`}
                    />
                    <span className="text-xs font-medium text-muted-foreground">{t.app.tokens.otherClients}</span>
                    <CodeBlock
                        lang="json"
                        code={JSON.stringify(
                            {
                                mcpServers: {
                                    openlingq: {
                                        type: 'http',
                                        url: endpoint,
                                        headers: { Authorization: `Bearer ${shown}` },
                                    },
                                },
                            },
                            null,
                            2,
                        )}
                    />
                </InsetCard>

                <Form action="/settings/tokens" method="post" resetOnSuccess>
                    {({ errors, processing }) => (
                        <InsetCard
                            title={t.app.tokens.title}
                            description={t.app.tokens.hint}
                            footer={
                                <>
                                    <span>{t.app.tokens.footer}</span>
                                    <Button type="submit" size="sm" disabled={processing}>
                                        {processing && <Spinner data-icon="inline-start" />}
                                        {t.app.tokens.create}
                                    </Button>
                                </>
                            }
                        >
                            <Field data-invalid={!!errors.name}>
                                <FieldLabel htmlFor="name">{t.app.tokens.name}</FieldLabel>
                                <Input
                                    id="name"
                                    name="name"
                                    placeholder="Claude Desktop"
                                    required
                                    aria-invalid={!!errors.name}
                                />
                                <FieldError>{errors.name}</FieldError>
                            </Field>

                            {tokens.length > 0 && (
                                <ul className="flex flex-col divide-y rounded-lg border">
                                    {tokens.map((item) => (
                                        <li key={item.id} className="flex items-center gap-3 px-3 py-2">
                                            <span className="flex size-8 shrink-0 items-center justify-center rounded-md border bg-background text-muted-foreground">
                                                <KeyIcon className="size-4" />
                                            </span>
                                            <span className="flex min-w-0 flex-1 flex-col">
                                                <span className="truncate font-medium">{item.name}</span>
                                                <span className="text-xs text-muted-foreground">
                                                    {item.last_used_at
                                                        ? `${t.app.tokens.lastUsed} ${date(item.last_used_at, { dateStyle: 'medium', timeStyle: 'short' })}`
                                                        : t.app.tokens.neverUsed}
                                                </span>
                                            </span>
                                            <Button
                                                type="button"
                                                variant="ghost"
                                                size="icon-sm"
                                                aria-label={t.app.tokens.revoke}
                                                onClick={() =>
                                                    confirm(t.app.tokens.revokeConfirm) &&
                                                    router.delete(`/settings/tokens/${item.id}`)
                                                }
                                            >
                                                <Trash2Icon />
                                            </Button>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </InsetCard>
                    )}
                </Form>
            </div>
        </AppLayout>
    );
}
