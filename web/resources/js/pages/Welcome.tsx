import { usePage } from '@inertiajs/react';

import { Faq } from '@/components/faq';
import {
    Features,
    FinalCta,
    Hero,
    PricingTeaser,
    Roadmap,
    Sentences,
    Stats,
    YourData,
} from '@/components/landing/sections';
import { Section } from '@/components/landing/section';
import MarketingLayout from '@/layouts/marketing-layout';
import { useI18n } from '@/lib/i18n';
import { useCloudPrices } from '@/lib/pricing';

export default function Welcome() {
    const { name } = usePage().props;
    const { t, format } = useI18n();
    const prices = useCloudPrices();

    return (
        <MarketingLayout title={`${name}: ${t.home.title}`} description={format(t.meta.description, { name })}>
            <Hero />
            <Sentences />
            <Stats />
            <Features />
            <YourData />
            <Roadmap />
            <PricingTeaser />
            <Section className="sm:py-24">
                <Faq
                    title={t.pricing.faqTitle}
                    items={t.pricing.faq.map((item) => ({
                        question: item.question,
                        answer: format(item.answer, { name, ...prices }),
                    }))}
                />
            </Section>
            <FinalCta />
        </MarketingLayout>
    );
}
