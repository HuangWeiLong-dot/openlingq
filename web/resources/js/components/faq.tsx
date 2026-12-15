import { Add01Icon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import type { ReactNode } from 'react';

import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '@/components/ui/accordion';

export interface FaqItem {
    question: string;
    answer: ReactNode;
}

/** Two-column FAQ (questions split across columns), "+" turning into "×" when open. */
export function Faq({ title, items }: { title: string; items: FaqItem[] }) {
    const half = Math.ceil(items.length / 2);
    const columns = [items.slice(0, half), items.slice(half)];

    return (
        <section aria-labelledby="faq-title" className="flex flex-col gap-4">
            <h2 id="faq-title" className="text-lg font-semibold tracking-tight">
                {title}
            </h2>
            <div className="grid gap-x-10 md:grid-cols-2">
                {columns.map((column, index) => (
                    <Accordion key={index} className="border-b md:border-b-0">
                        {column.map((item) => (
                            <AccordionItem
                                key={item.question}
                                value={item.question}
                                className="border-b last:border-b-0 md:last:border-b"
                            >
                                <AccordionTrigger className="cursor-pointer items-center py-3.5 text-left text-sm font-medium hover:no-underline [&_[data-slot=accordion-trigger-icon]]:hidden">
                                    {item.question}
                                    <HugeiconsIcon
                                        icon={Add01Icon}
                                        aria-hidden="true"
                                        className="size-4 shrink-0 text-muted-foreground transition-transform duration-200 group-aria-expanded/accordion-trigger:rotate-45"
                                    />
                                </AccordionTrigger>
                                <AccordionContent className="pb-4 text-sm leading-relaxed text-muted-foreground">
                                    {item.answer}
                                </AccordionContent>
                            </AccordionItem>
                        ))}
                    </Accordion>
                ))}
            </div>
        </section>
    );
}
