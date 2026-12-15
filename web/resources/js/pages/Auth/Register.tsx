import { Form, Link } from '@inertiajs/react';

import { SocialButtons } from '@/components/auth/social-buttons';
import { SubmitButton } from '@/components/auth/submit-button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import AuthLayout from '@/layouts/auth-layout';
import { useI18n } from '@/lib/i18n';

export default function Register() {
    const { t } = useI18n();

    return (
        <AuthLayout
            title={t.register.title}
            description={
                <>
                    {t.register.haveAccount}{' '}
                    <Link href="/login" className="font-medium text-foreground underline-offset-4 hover:underline">
                        {t.register.signIn}
                    </Link>
                </>
            }
        >
            <Form action="/register" method="post" resetOnError={['password']}>
                {({ errors, processing }) => (
                    <FieldGroup>
                        <SocialButtons />

                        <Field data-invalid={!!errors.name}>
                            <FieldLabel htmlFor="name">{t.auth.name}</FieldLabel>
                            <Input
                                id="name"
                                name="name"
                                autoComplete="name"
                                placeholder={t.auth.namePlaceholder}
                                required
                                autoFocus
                                aria-invalid={!!errors.name}
                            />
                            <FieldError>{errors.name}</FieldError>
                        </Field>

                        <Field data-invalid={!!errors.email}>
                            <FieldLabel htmlFor="email">{t.auth.email}</FieldLabel>
                            <Input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                placeholder={t.auth.emailPlaceholder}
                                required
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
                                autoComplete="new-password"
                                placeholder="••••••••"
                                minLength={8}
                                required
                                aria-invalid={!!errors.password}
                            />
                            {errors.password ? (
                                <FieldError>{errors.password}</FieldError>
                            ) : (
                                <FieldDescription>{t.register.passwordHint}</FieldDescription>
                            )}
                        </Field>

                        <SubmitButton processing={processing}>{t.register.submit}</SubmitButton>
                    </FieldGroup>
                )}
            </Form>
        </AuthLayout>
    );
}
