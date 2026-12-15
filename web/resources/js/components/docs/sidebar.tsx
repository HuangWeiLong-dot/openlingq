import { ArrowRight01Icon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { DocsIcon } from '@/components/docs/icons';
import { useDocsStrings } from '@/components/docs/strings';
import type { DocsNode } from '@/components/docs/types';
import {
    SidebarGroup,
    SidebarGroupLabel,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarMenuSub,
    SidebarMenuSubButton,
    SidebarMenuSubItem,
    useSidebar,
} from '@/components/ui/sidebar';
import { cn } from '@/lib/utils';

function contains(node: DocsNode, url: string): boolean {
    return node.url === url || (node.children ?? []).some((child) => contains(child, url));
}

/** The tree cut at its separators: one sidebar group each. */
function groups(tree: DocsNode[]) {
    const result: { title?: string; nodes: DocsNode[] }[] = [];
    for (const node of tree) {
        if (node.type === 'separator') {
            result.push({ title: node.title, nodes: [] });
        } else {
            if (result.length === 0) result.push({ nodes: [] });
            result[result.length - 1].nodes.push(node);
        }
    }

    return result.filter((group) => group.nodes.length > 0);
}

function Folder({ node, current, close }: { node: DocsNode; current: string; close: () => void }) {
    const s = useDocsStrings();
    const inside = contains(node, current);
    const [open, setOpen] = useState(inside);

    return (
        <SidebarMenuItem>
            <SidebarMenuButton aria-expanded={open} onClick={() => setOpen(!open)}>
                {node.icon && <DocsIcon name={node.icon} />}
                <span>{node.title}</span>
                <HugeiconsIcon
                    icon={ArrowRight01Icon}
                    className={cn('ms-auto transition-transform', open && 'rotate-90')}
                />
            </SidebarMenuButton>
            {open && (
                <SidebarMenuSub>
                    {(node.children ?? []).map((child) => (
                        <SidebarMenuSubItem key={child.url ?? child.title}>
                            <SidebarMenuSubButton
                                isActive={child.url === current}
                                render={<Link href={child.url ?? '/docs'} onClick={close} />}
                            >
                                <span>{child.overview ? s.overview : child.title}</span>
                            </SidebarMenuSubButton>
                        </SidebarMenuSubItem>
                    ))}
                </SidebarMenuSub>
            )}
        </SidebarMenuItem>
    );
}

/** The documentation's page tree, as the inset sidebar's groups. */
export function DocsSidebar({ tree, current }: { tree: DocsNode[]; current: string }) {
    const { isMobile, setOpenMobile } = useSidebar();
    const close = () => isMobile && setOpenMobile(false);

    return groups(tree).map((group, index) => (
        <SidebarGroup key={group.title ?? index}>
            {group.title && <SidebarGroupLabel>{group.title}</SidebarGroupLabel>}
            <SidebarMenu>
                {group.nodes.map((node) =>
                    node.type === 'folder' ? (
                        // Remount when the page changes, so the folder of the new page opens.
                        <Folder
                            key={`${node.title}-${contains(node, current)}`}
                            node={node}
                            current={current}
                            close={close}
                        />
                    ) : (
                        <SidebarMenuItem key={node.url}>
                            <SidebarMenuButton
                                isActive={node.url === current}
                                render={<Link href={node.url ?? '/docs'} onClick={close} />}
                            >
                                {node.icon && <DocsIcon name={node.icon} />}
                                <span>{node.title}</span>
                            </SidebarMenuButton>
                        </SidebarMenuItem>
                    ),
                )}
            </SidebarMenu>
        </SidebarGroup>
    ));
}
