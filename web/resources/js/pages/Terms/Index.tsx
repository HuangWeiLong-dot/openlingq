import { Link, router, usePage } from '@inertiajs/react';
import { SearchIcon, Trash2Icon } from '@/components/icons';
import { useEffect, useState } from 'react';

import { Illustration } from '@/components/illustration';
import { Button } from '@/components/ui/button';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group';
import { InsetCard } from '@/components/ui/inset-card';
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import AppLayout from '@/layouts/app-layout';
import { save } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import type { TermStatus } from '@/types/inertia';

interface Term {
    id: number;
    language: string;
    text: string;
    status: TermStatus;
    meaning: string | null;
    context: string | null;
    due_at: string | null;
    lemma?: { text: string } | null;
}

interface Page<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
}

const filters = ['', 'learning', 'known', 'ignored'] as const;

export default function Index({
    terms,
    filters: current,
}: {
    terms: Page<Term>;
    filters: { status: string; search: string };
}) {
    const { t, format, plural, date } = useI18n();
    const { url } = usePage();
    const [search, setSearch] = useState(current.search ?? '');
    const [rows, setRows] = useState(terms.data);
    useEffect(() => setRows(terms.data), [terms.data]);

    useEffect(() => {
        if (search === (current.search ?? '')) {
            return;
        }
        const timer = setTimeout(() => {
            router.get(
                '/vocabulary',
                { status: current.status || undefined, search: search || undefined },
                { preserveState: true, replace: true },
            );
        }, 300);

        return () => clearTimeout(timer);
    }, [search, current.status, current.search]);

    const setStatus = async (term: Term, status: TermStatus) => {
        setRows((list) => list.map((row) => (row.id === term.id ? { ...row, status } : row)));
        // Leaving out the meaning and root form keeps them as they are.
        await save('POST', '/terms', { language: term.language, text: term.text, status });
    };
    const forget = async (term: Term) => {
        setRows((list) => list.filter((row) => row.id !== term.id));
        await save('DELETE', `/terms/${term.id}`);
    };

    return (
        <AppLayout title={t.app.nav.vocabulary}>
            <div className="mx-auto flex w-full max-w-5xl flex-col gap-4">
                <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <Tabs
                        value={current.status ?? ''}
                        onValueChange={(status) =>
                            router.get(
                                '/vocabulary',
                                { status: status || undefined, search: search || undefined },
                                { preserveState: true },
                            )
                        }
                    >
                        <TabsList className="w-full group-data-horizontal/tabs:h-9 sm:w-fit sm:group-data-horizontal/tabs:h-8">
                            {filters.map((status) => (
                                <TabsTrigger key={status} value={status}>
                                    {status ? t.app.status[status] : t.app.vocabulary.all}
                                </TabsTrigger>
                            ))}
                        </TabsList>
                    </Tabs>
                    <InputGroup className="sm:max-w-64">
                        <InputGroupAddon>
                            <SearchIcon />
                        </InputGroupAddon>
                        <InputGroupInput
                            type="search"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder={t.app.vocabulary.search}
                            aria-label={t.app.vocabulary.search}
                        />
                    </InputGroup>
                </div>

                <InsetCard
                    title={plural(t.app.vocabulary.count, terms.total)}
                    description={t.app.vocabulary.hint}
                    footer={
                        terms.last_page > 1 ? (
                            <>
                                <span>
                                    {format(t.app.vocabulary.page, {
                                        page: terms.current_page,
                                        pages: terms.last_page,
                                    })}
                                </span>
                                <span className="flex gap-2">
                                    <Button
                                        variant="outline"
                                        size="sm"
                                        disabled={!terms.prev_page_url}
                                        nativeButton={!terms.prev_page_url}
                                        render={
                                            terms.prev_page_url ? (
                                                <Link href={terms.prev_page_url} preserveState />
                                            ) : undefined
                                        }
                                    >
                                        {t.app.vocabulary.previous}
                                    </Button>
                                    <Button
                                        variant="outline"
                                        size="sm"
                                        disabled={!terms.next_page_url}
                                        nativeButton={!terms.next_page_url}
                                        render={
                                            terms.next_page_url ? (
                                                <Link href={terms.next_page_url} preserveState />
                                            ) : undefined
                                        }
                                    >
                                        {t.app.vocabulary.next}
                                    </Button>
                                </span>
                            </>
                        ) : undefined
                    }
                >
                    {rows.length === 0 ? (
                        <Empty key={url}>
                            <EmptyHeader>
                                <EmptyMedia>
                                    <Illustration name="book" className="w-32 -rotate-3" />
                                </EmptyMedia>
                                <EmptyTitle>{t.app.vocabulary.emptyTitle}</EmptyTitle>
                                <EmptyDescription>{t.app.vocabulary.emptyHint}</EmptyDescription>
                            </EmptyHeader>
                        </Empty>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>{t.app.vocabulary.word}</TableHead>
                                    <TableHead className="hidden sm:table-cell">{t.app.reader.meaning}</TableHead>
                                    <TableHead className="hidden md:table-cell">{t.app.vocabulary.due}</TableHead>
                                    <TableHead className="w-32 min-w-32">{t.app.vocabulary.status}</TableHead>
                                    <TableHead className="w-10" />
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {rows.map((term) => (
                                    <TableRow key={term.id}>
                                        <TableCell
                                            lang={term.language}
                                            className="w-full max-w-0 font-medium whitespace-normal sm:w-auto sm:max-w-none"
                                        >
                                            <span className="break-words">{term.text}</span>
                                            {term.lemma && (
                                                <span className="ms-2 text-xs font-normal text-muted-foreground">
                                                    ← {term.lemma.text}
                                                </span>
                                            )}
                                            {term.meaning && (
                                                <span className="block truncate text-xs font-normal text-muted-foreground sm:hidden">
                                                    {term.meaning}
                                                </span>
                                            )}
                                        </TableCell>
                                        <TableCell className="hidden max-w-72 truncate text-muted-foreground sm:table-cell">
                                            {term.meaning}
                                        </TableCell>
                                        <TableCell className="hidden text-muted-foreground md:table-cell">
                                            {term.status === 'learning' && term.due_at
                                                ? date(term.due_at, { dateStyle: 'medium' })
                                                : '—'}
                                        </TableCell>
                                        <TableCell>
                                            <NativeSelect
                                                size="sm"
                                                value={term.status}
                                                aria-label={t.app.vocabulary.status}
                                                onChange={(e) => void setStatus(term, e.target.value as TermStatus)}
                                            >
                                                {(['learning', 'known', 'ignored'] as const).map((s) => (
                                                    <NativeSelectOption key={s} value={s}>
                                                        {t.app.status[s]}
                                                    </NativeSelectOption>
                                                ))}
                                            </NativeSelect>
                                        </TableCell>
                                        <TableCell>
                                            <Button
                                                variant="ghost"
                                                size="icon-sm"
                                                aria-label={t.app.vocabulary.forget}
                                                onClick={() => void forget(term)}
                                            >
                                                <Trash2Icon />
                                            </Button>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </InsetCard>
            </div>
        </AppLayout>
    );
}
