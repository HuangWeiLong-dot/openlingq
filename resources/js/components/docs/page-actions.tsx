import {
    ArrowDown01Icon,
    ChatGptIcon,
    ClaudeIcon,
    Copy01Icon,
    FileCodeIcon,
    PencilEdit02Icon,
    Tick02Icon,
} from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { useState } from 'react';

import { useDocsStrings } from '@/components/docs/strings';
import type { DocsPage } from '@/components/docs/types';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

const button =
    'inline-flex h-8 items-center gap-1.5 rounded-lg border bg-background px-2.5 text-[13px] font-medium text-foreground/80 transition-colors hover:bg-muted hover:text-foreground [&_svg]:size-3.5';

/**
 * The page for AI assistants: its Markdown (docs/markdown.go) to copy, or to
 * open in Claude or ChatGPT, and the MDX to edit on GitHub.
 */
export function PageActions({ page, origin }: { page: DocsPage; origin: string }) {
    const s = useDocsStrings();
    const [copied, setCopied] = useState(false);
    const markdownUrl = origin + page.markdownUrl;
    const prompt = encodeURIComponent(s.askAbout.replace(':url', markdownUrl));

    function copy() {
        const text = fetch(page.markdownUrl).then((response) => response.text());
        // Safari only allows writing to the clipboard during the click, so
        // the write starts now and waits for the text.
        const write =
            typeof ClipboardItem === 'undefined'
                ? text.then((value) => navigator.clipboard.writeText(value))
                : navigator.clipboard.write([
                      new ClipboardItem({
                          'text/plain': text.then((value) => new Blob([value], { type: 'text/plain' })),
                      }),
                  ]);
        void write.then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 1500);
        });
    }

    return (
        <div className="flex flex-wrap items-center gap-2">
            <button type="button" className={button} onClick={copy}>
                <HugeiconsIcon icon={copied ? Tick02Icon : Copy01Icon} />
                {copied ? s.copied : s.copyMarkdown}
            </button>
            <DropdownMenu>
                <DropdownMenuTrigger className={button}>
                    {s.openIn}
                    <HugeiconsIcon icon={ArrowDown01Icon} />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="start" className="min-w-48">
                    <DropdownMenuItem render={<a href={page.markdownUrl} target="_blank" rel="noreferrer" />}>
                        <HugeiconsIcon icon={FileCodeIcon} />
                        {s.viewMarkdown}
                    </DropdownMenuItem>
                    <DropdownMenuItem
                        render={<a href={`https://claude.ai/new?q=${prompt}`} target="_blank" rel="noreferrer" />}
                    >
                        <HugeiconsIcon icon={ClaudeIcon} />
                        {s.openInClaude}
                    </DropdownMenuItem>
                    <DropdownMenuItem
                        render={
                            <a
                                href={`https://chatgpt.com/?hints=search&q=${prompt}`}
                                target="_blank"
                                rel="noreferrer"
                            />
                        }
                    >
                        <HugeiconsIcon icon={ChatGptIcon} />
                        {s.openInChatGPT}
                    </DropdownMenuItem>
                    <DropdownMenuItem render={<a href={page.editUrl} target="_blank" rel="noreferrer" />}>
                        <HugeiconsIcon icon={PencilEdit02Icon} />
                        {s.editOnGitHub}
                    </DropdownMenuItem>
                </DropdownMenuContent>
            </DropdownMenu>
        </div>
    );
}
