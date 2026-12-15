import { Form, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { InsetCard } from '@/components/ui/inset-card';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';

export default function Password() {
    const { has_password: hasPassword } = usePage<{ has_password: boolean }>().props;
    const { t } = useI18n();
    const p = t.app.password;

    return (
        <AppLayout title={p.title}>
            <div className="mx-auto w-full max-w-3xl">
                <InsetCard
                    title={hasPassword ? p.change : p.set}
                    description={hasPassword ? p.changeDescription : p.setDescription}
                >
                    <Form
                        action="/settings/password"
                        method="put"
                        resetOnSuccess
                        resetOnError
                        options={{ preserveScroll: true }}
                    >
                        {({ errors, processing }) => (
                            <FieldGroup className="max-w-sm">
                                {hasPassword && (
                                    <Field data-invalid={!!errors.current_password}>
                                        <FieldLabel htmlFor="current_password">{p.current}</FieldLabel>
                                        <Input
                                            id="current_password"
                                            name="current_password"
                                            type="password"
                                            autoComplete="current-password"
                                            required
                                            aria-invalid={!!errors.current_password}
                                        />
                                        <FieldError>{errors.current_password}</FieldError>
                                    </Field>
                                )}
                                <Field data-invalid={!!errors.password}>
                                    <FieldLabel htmlFor="password">{p.new}</FieldLabel>
                                    <Input
                                        id="password"
                                        name="password"
                                        type="password"
                                        autoComplete="new-password"
                                        minLength={8}
                                        required
                                        aria-invalid={!!errors.password}
                                    />
                                    <FieldError>{errors.password}</FieldError>
                                </Field>
                                <Button type="submit" disabled={processing} className="w-fit">
                                    {processing && <Spinner />}
                                    {p.save}
                                </Button>
                            </FieldGroup>
                        )}
                    </Form>
                </InsetCard>
            </div>
        </AppLayout>
    );
}
