import { Form, Link, usePage } from '@inertiajs/react';
import { AlertCircleIcon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';

import { SocialButtons } from '@/components/auth/social-buttons';
import { SubmitButton } from '@/components/auth/submit-button';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import AuthLayout from '@/layouts/auth-layout';
import { useI18n } from '@/lib/i18n';

export default function Login() {
    const { flash, props } = usePage();
    const { t } = useI18n();
    const notice = flash.error ?? props.status;

    return (
        <AuthLayout
            title={t.login.title}
            description={
                props.auth.registration && (
                    <>
                        {t.login.newHere}{' '}
                        <Link
                            href="/register"
                            className="font-medium text-foreground underline-offset-4 hover:underline"
                        >
                            {t.login.createAccount}
                        </Link>
                    </>
                )
            }
        >
            {typeof notice === 'string' && notice !== '' && (
                <Alert variant="destructive">
                    <HugeiconsIcon icon={AlertCircleIcon} />
                    <AlertDescription>{notice}</AlertDescription>
                </Alert>
            )}

            <Form action="/login" method="post" resetOnError={['password']}>
                {({ errors, processing }) => (
                    <FieldGroup>
                        <SocialButtons />

                        <Field data-invalid={!!errors.email}>
                            <FieldLabel htmlFor="email">{t.auth.email}</FieldLabel>
                            <Input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                placeholder={t.auth.emailPlaceholder}
                                required
                                autoFocus
                                aria-invalid={!!errors.email}
                            />
                            <FieldError>{errors.email}</FieldError>
                        </Field>

                        <Field data-invalid={!!errors.password}>
                            <FieldLabel htmlFor="password">{t.auth.password}</FieldLabel>
                            <Input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                placeholder="••••••••"
                                required
                                aria-invalid={!!errors.password}
                            />
                            <FieldError>{errors.password}</FieldError>
                        </Field>

                        <Field orientation="horizontal">
                            <Checkbox id="remember" name="remember" />
                            <FieldLabel htmlFor="remember" className="font-normal">
                                {t.login.remember}
                            </FieldLabel>
                        </Field>

                        <SubmitButton processing={processing}>{t.login.submit}</SubmitButton>
                    </FieldGroup>
                )}
            </Form>
        </AuthLayout>
    );
}
