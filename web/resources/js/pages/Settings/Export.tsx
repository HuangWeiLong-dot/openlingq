import { DownloadIcon, FileJsonIcon, FileSpreadsheetIcon, LayersIcon } from '@/components/icons';

import { Button } from '@/components/ui/button';
import { InsetCard } from '@/components/ui/inset-card';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';

const formats = [
    { format: 'anki', icon: LayersIcon },
    { format: 'csv', icon: FileSpreadsheetIcon },
    { format: 'json', icon: FileJsonIcon },
] as const;

export default function Export() {
    const { t } = useI18n();

    return (
        <AppLayout title={t.app.nav.export}>
            <div className="mx-auto grid w-full max-w-3xl gap-4">
                {formats.map(({ format, icon: Icon }) => (
                    <InsetCard
                        key={format}
                        title={
                            <span className="flex items-center gap-2">
                                <Icon className="size-4 text-muted-foreground" />
                                {t.app.export[format].title}
                            </span>
                        }
                        description={t.app.export[format].description}
                        action={
                            <Button
                                size="sm"
                                variant="outline"
                                nativeButton={false}
                                render={<a href={`/exports/${format}`} download />}
                            >
                                <DownloadIcon />
                                {t.app.export.download}
                            </Button>
                        }
                    />
                ))}
                <p className="text-center text-sm text-muted-foreground">{t.app.export.yours}</p>
            </div>
        </AppLayout>
    );
}
