import { Faq } from '@/components/faq';
import { Section } from '@/components/landing/section';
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
import MarketingLayout from '@/layouts/marketing-layout';
import { useI18n } from '@/lib/i18n';

interface Question {
    question: string;
    answer: string;
}

/** The landing page. Its FAQ comes from the server, which also gives it to search engines as structured data. */
export default function Welcome({ faq }: { faq: Question[] }) {
    const { t } = useI18n();

    return (
        <MarketingLayout>
            <Hero />
            <Sentences />
            <Stats />
            <Features />
            <YourData />
            <Roadmap />
            <PricingTeaser />
            <Section id="faq" className="sm:py-24">
                <Faq title={t.faq.title} items={faq} />
            </Section>
            <FinalCta />
        </MarketingLayout>
    );
}
