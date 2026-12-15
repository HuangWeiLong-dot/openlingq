import { router } from '@inertiajs/react';
import { ChevronDownIcon, LogOutIcon } from 'lucide-react';

import { LanguageSubmenu } from '@/components/language-switcher';
import { ThemeSwitcher } from '@/components/theme-switcher';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useI18n } from '@/lib/i18n';
import type { User } from '@/types/inertia';

function initials(name: string) {
    return name
        .split(/\s+/)
        .filter(Boolean)
        .slice(0, 2)
        .map((part) => part[0]?.toUpperCase())
        .join('');
}

/** The signed-in user's button in the header: theme, language and sign out. */
export function UserMenu({ user }: { user: User }) {
    const { t } = useI18n();

    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                aria-label={t.userMenu.label}
                className="flex h-9 shrink-0 cursor-pointer items-center gap-2 rounded-full py-1 ps-3 pe-1.5 text-sm font-medium transition-colors outline-none hover:bg-foreground/5 focus-visible:ring-2 focus-visible:ring-ring/50 data-popup-open:bg-foreground/5"
            >
                <span className="hidden max-w-48 truncate sm:inline">{user.name}</span>
                <Avatar className="size-7">
                    <AvatarFallback className="text-xs">{initials(user.name)}</AvatarFallback>
                </Avatar>
                <ChevronDownIcon className="size-3 opacity-60" strokeWidth={2.5} aria-hidden="true" />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" sideOffset={6} className="w-60">
                <DropdownMenuGroup>
                    <DropdownMenuLabel className="flex flex-col gap-0.5">
                        <span className="truncate text-sm font-medium text-foreground">{user.name}</span>
                        <span className="truncate text-xs font-normal">{user.email}</span>
                    </DropdownMenuLabel>
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <div className="flex items-center justify-between gap-2 py-1 ps-1.5 pe-0.5">
                    <span className="text-sm">{t.userMenu.theme}</span>
                    <ThemeSwitcher />
                </div>
                <DropdownMenuGroup>
                    <LanguageSubmenu />
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuItem className="cursor-pointer" onClick={() => router.post('/logout')}>
                    <LogOutIcon aria-hidden="true" />
                    {t.userMenu.signOut}
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
