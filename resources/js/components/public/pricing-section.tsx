import { ArrowDownRight, Building2, CalendarRange, KeyRound, Plus, UsersRound } from 'lucide-react';

import { Reveal } from '@/components/public/reveal';
import { editorialHeading, publicWidth } from '@/components/public/public-styles';
import { cn } from '@/lib/utils';

import { buttonVariants } from '@/components/ui/button';

const considerations = [
    {
        Icon: Building2,
        title: 'Properties and units',
        copy: 'Tell us how many places you manage and how your units are grouped.',
    },
    {
        Icon: CalendarRange,
        title: 'Booking channels',
        copy: 'Share the channels or websites that currently take your reservations.',
    },
    {
        Icon: KeyRound,
        title: 'Guest access',
        copy: 'Let us know if you use connected locks or have a manual check-in process.',
    },
    {
        Icon: UsersRound,
        title: 'Team and owners',
        copy: 'Tell us who handles arrivals, cleaning, finance and reporting to owners.',
    },
];

const questions = [
    {
        question: 'Can I connect my booking channels?',
        answer: 'Roommah connects supported channels through Channex. Tell us where you list your properties and we’ll check what can be connected for your setup.',
    },
    {
        question: 'What do guests need to download?',
        answer: 'Guests open their private link in a browser. They can use it for pre-check-in, arrival instructions and supported access details.',
    },
    {
        question: 'Can owners see their statements?',
        answer: 'Owner portal access is separate from staff access. Invited owners can view their own issued statements and download PDFs.',
    },
];

export function PricingSection() {
    return (
        <section
            id="pricing"
            aria-labelledby="pricing-title"
            className="brand-paper bg-background py-14 text-foreground sm:py-24"
        >
            <Reveal className={cn(publicWidth, 'grid gap-10 lg:gap-14')}>
                <div className="grid gap-6 lg:grid-cols-[1fr_1fr] lg:items-start lg:gap-12">
                    <div className="flex max-w-xl flex-col items-start gap-4">
                        <h2 id="pricing-title" className={editorialHeading}>
                            Pricing &amp; setup
                        </h2>
                        <p className="max-w-md leading-relaxed text-muted-foreground">
                            Public plans are being prepared. Tell us about your portfolio and we’ll follow up about
                            pricing and setup.
                        </p>
                        <a href="#contact" className={buttonVariants({ size: 'lg' })}>
                            Ask about pricing <ArrowDownRight aria-hidden="true" />
                        </a>
                    </div>
                    <div className="grid gap-4 rounded-xl border border-border bg-card p-5 sm:p-7">
                        <h3 className="text-lg font-semibold tracking-tight">What helps us scope it</h3>
                        <ul className="grid gap-x-6 gap-y-4 sm:grid-cols-2">
                            {considerations.map(({ Icon, title, copy }) => (
                                <li key={title} className="flex gap-2.5 border-t border-border pt-3">
                                    <Icon className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
                                    <div className="flex flex-col gap-1">
                                        <h4 className="text-sm font-semibold">{title}</h4>
                                        <p className="text-sm text-muted-foreground">{copy}</p>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    </div>
                </div>
                <section
                    id="faq"
                    aria-labelledby="faq-title"
                    className="grid gap-3 border-t border-border pt-6 lg:grid-cols-[1fr_1fr] lg:gap-12"
                >
                    <h3 id="faq-title" className="text-2xl font-semibold tracking-tight">
                        Before you get started
                    </h3>
                    <div className="divide-y divide-border">
                        {questions.map(({ question, answer }) => (
                            <details key={question} className="group">
                                <summary className="flex min-h-12 cursor-pointer list-none items-center justify-between gap-3 py-3 text-sm font-medium [&::-webkit-details-marker]:hidden">
                                    {question}
                                    <Plus
                                        className="size-4 shrink-0 text-primary group-open:rotate-45"
                                        aria-hidden="true"
                                    />
                                </summary>
                                <p className="max-w-xl pb-4 text-sm leading-relaxed text-muted-foreground">{answer}</p>
                            </details>
                        ))}
                    </div>
                </section>
            </Reveal>
        </section>
    );
}
