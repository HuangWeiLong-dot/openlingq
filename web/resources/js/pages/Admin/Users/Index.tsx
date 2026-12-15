import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { type Account, AccountBadges, AccountName, useAgo } from '@/components/admin/admin';
import { SearchIcon } from '@/components/icons';
import { Button } from '@/components/ui/button';
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group';
import { InsetCard } from '@/components/ui/inset-card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';

interface Page<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
}

const roles = ['', 'admins', 'suspended'] as const;

export default function Index({ users, filters }: { users: Page<Account>; filters: { search: string; role: string } }) {
    const { t, plural, format, date, number } = useI18n();
    const a = t.app.admin;
    const ago = useAgo();
    const me = usePage().props.auth.user?.id;
    const [search, setSearch] = useState(filters.search ?? '');

    const visit = (params: { search?: string; role?: string }) =>
        router.get(
            '/admin/users',
            { search: params.search || undefined, role: params.role || undefined },
            {
                preserveState: true,
                replace: true,
            },
        );

    useEffect(() => {
        if (search === (filters.search ?? '')) {
            return;
        }
        const timer = setTimeout(() => visit({ search, role: filters.role }), 300);

        return () => clearTimeout(timer);
    }, [search, filters.search, filters.role]);

    return (
        <AppLayout title={t.app.nav.users} parent={t.app.nav.admin}>
            <div className="mx-auto flex w-full max-w-6xl flex-col gap-4">
                <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <Tabs value={filters.role ?? ''} onValueChange={(role) => visit({ search, role })}>
                        <TabsList className="w-full group-data-horizontal/tabs:h-9 sm:w-fit sm:group-data-horizontal/tabs:h-8">
                            {roles.map((role) => (
                                <TabsTrigger key={role} value={role}>
                                    {role ? a.filters[role] : a.filters.all}
                                </TabsTrigger>
                            ))}
                        </TabsList>
                    </Tabs>
                    <InputGroup className="sm:max-w-72">
                        <InputGroupAddon>
                            <SearchIcon />
                        </InputGroupAddon>
                        <InputGroupInput
                            type="search"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder={a.search}
                            aria-label={a.search}
                        />
                    </InputGroup>
                </div>

                <InsetCard
                    title={plural(a.count, users.total)}
                    footer={
                        users.last_page > 1 ? (
                            <>
                                <span>
                                    {format(t.app.vocabulary.page, {
                                        page: users.current_page,
                                        pages: users.last_page,
                                    })}
                                </span>
                                <span className="flex gap-2">
                                    {(
                                        [
                                            [users.prev_page_url, t.app.vocabulary.previous],
                                            [users.next_page_url, t.app.vocabulary.next],
                                        ] as const
                                    ).map(([url, label]) => (
                                        <Button
                                            key={label}
                                            variant="outline"
                                            size="sm"
                                            disabled={!url}
                                            nativeButton={!url}
                                            render={url ? <Link href={url} preserveState /> : undefined}
                                        >
                                            {label}
                                        </Button>
                                    ))}
                                </span>
                            </>
                        ) : undefined
                    }
                >
                    {users.data.length === 0 ? (
                        <p className="text-sm text-muted-foreground">{a.empty}</p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>{a.columns.account}</TableHead>
                                    <TableHead className="hidden md:table-cell">{a.columns.joined}</TableHead>
                                    <TableHead className="hidden sm:table-cell">{a.columns.lastSeen}</TableHead>
                                    <TableHead className="hidden text-right lg:table-cell">
                                        {a.columns.lessons}
                                    </TableHead>
                                    <TableHead className="hidden text-right lg:table-cell">{a.columns.words}</TableHead>
                                    <TableHead className="w-0" />
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {users.data.map((account) => (
                                    <TableRow key={account.id}>
                                        <TableCell className="max-w-72">
                                            <AccountName account={account} you={account.id === me} />
                                        </TableCell>
                                        <TableCell className="hidden text-muted-foreground md:table-cell">
                                            {date(account.created_at)}
                                        </TableCell>
                                        <TableCell className="hidden text-muted-foreground sm:table-cell">
                                            {ago(account.last_seen_at)}
                                        </TableCell>
                                        <TableCell className="hidden text-right tabular-nums lg:table-cell">
                                            {number(account.lessons)}
                                        </TableCell>
                                        <TableCell className="hidden text-right tabular-nums lg:table-cell">
                                            {number(account.words)}
                                        </TableCell>
                                        <TableCell>
                                            <span className="flex justify-end gap-1.5">
                                                <AccountBadges account={account} />
                                            </span>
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
