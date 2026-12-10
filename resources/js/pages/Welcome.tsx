import { Head } from '@inertiajs/react';
import { ArrowDown, ArrowRight, ArrowUpRight } from 'lucide-react';

import { ContactSection } from '@/components/public/contact-section';
import { FeaturesSection } from '@/components/public/features-section';
import { PricingSection } from '@/components/public/pricing-section';
import { FeatureShowcase } from '@/components/public/feature-showcase';
import { ProductTour } from '@/components/public/product-tour';
import { editorialHeading, publicWidth } from '@/components/public/public-styles';
import { Reveal } from '@/components/public/reveal';
import { buttonVariants } from '@/components/ui/button';
import { PublicLayout } from '@/layouts/public-layout';
import { cn } from '@/lib/utils';

import apartment from '../../images/roommah-apartment.webp';
import courtyard from '../../images/roommah-courtyard.webp';
import terrace from '../../images/roommah-terrace.webp';

const audiences = [
    {
        title: 'Homestay hosts',
        copy: 'Keep your bookings, guest instructions and cleaning assignments together.',
    },
    {
        title: 'Serviced apartments',
        copy: 'See availability and arrivals across units, and coordinate handoffs with your team.',
    },
    {
        title: 'Property managers',
        copy: 'Run day-to-day operations across properties and give each owner a clear breakdown.',
    },
];

export default function Welcome() {
    return (
        <PublicLayout>
            <Head title="Roommah · Short-stay property management">
                <meta
                    name="description"
                    content="Run short-stay bookings, guest arrivals, cleaning and owner statements in Roommah. Built for hosts and property management teams in Malaysia and Southeast Asia."
                />
            </Head>

            <section className="relative isolate grid min-h-dvh items-end" aria-labelledby="welcome-title">
                <img
                    src={courtyard}
                    alt=""
                    width={1920}
                    height={1280}
                    fetchPriority="high"
                    className="absolute inset-0 -z-10 size-full object-cover object-[66%_center] max-sm:object-[73%_center]"
                />
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0 -z-10 bg-(image:--hero-scrim) max-sm:bg-(image:--hero-mobile-scrim)"
                />
                <Reveal
                    className={cn(
                        publicWidth,
                        'grid gap-5 pt-32 pb-[max(2rem,env(safe-area-inset-bottom))] [@media(orientation:landscape)_and_(max-height:500px)]:pt-24 [@media(orientation:landscape)_and_(max-height:500px)]:pb-4 lg:grid-cols-[2fr_1fr] lg:items-end lg:gap-12 lg:[@media(min-height:501px)]:pb-[max(3rem,7dvh)]',
                    )}
                >
                    <div className="flex flex-col gap-3 sm:gap-4">
                        <p className="text-xs font-medium tracking-wide text-primary sm:text-sm">
                            Short-stay management · Malaysia &amp; Southeast Asia
                        </p>
                        <h1
                            id="welcome-title"
                            className={cn(
                                editorialHeading,
                                'text-wrap text-[clamp(2.65rem,5.65vw,5.5rem)] uppercase max-sm:text-[clamp(2.15rem,10.7vw,2.65rem)] leading-[0.98]',
                            )}
                        >
                            From booking
                            <br className="hidden sm:block" /> to owner payout.
                        </h1>
                    </div>
                    <div className="flex max-w-sm flex-col items-start gap-4 border-t border-foreground/35 pt-4 lg:gap-5 lg:pb-1">
                        <p className="text-sm leading-relaxed text-foreground sm:text-base">
                            Give guests an easy arrival, give your team a clear handoff, and show owners what they
                            earned.
                        </p>
                        <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
                            <a href="#product-tour" className={cn(buttonVariants({ size: 'lg' }), 'rounded-full')}>
                                Explore Roommah <ArrowDown aria-hidden="true" />
                            </a>
                            <a
                                href="#contact"
                                className="inline-flex min-h-10 items-center gap-1 text-sm font-medium underline-offset-4 hover:underline"
                            >
                                Get in touch <ArrowUpRight className="size-3.5" aria-hidden="true" />
                            </a>
                        </div>
                    </div>
                </Reveal>
            </section>

            <section className="brand-paper bg-background py-14 text-foreground sm:py-24" aria-labelledby="host-types">
                <Reveal className={cn(publicWidth, 'grid gap-x-12 gap-y-7 sm:grid-cols-2 sm:gap-y-12 lg:grid-cols-12')}>
                    <div className="flex max-w-xl flex-col items-start gap-5 lg:col-span-7">
                        <h2 id="host-types" className={cn(editorialHeading, 'uppercase')}>
                            <span className="text-primary">More room</span> to host well.
                        </h2>
                        <p className="max-w-sm text-base leading-relaxed text-muted-foreground lg:ml-auto">
                            Run the work behind a great stay, whether you manage a neighbourhood homestay, serviced
                            apartments or homes on behalf of owners.
                        </p>
                    </div>
                    <img
                        src={terrace}
                        alt="A homestay terrace laid for two overlooking tropical hills"
                        width={940}
                        height={1410}
                        loading="lazy"
                        className="aspect-4/5 h-full max-h-155 w-full object-cover sm:row-span-2 lg:col-span-4 lg:col-start-9"
                    />
                    <div className="grid gap-5 lg:col-span-7 lg:grid-cols-2 lg:items-start lg:gap-6">
                        <img
                            src={apartment}
                            alt="Sunlit serviced apartment with tropical greenery beyond the windows"
                            width={1440}
                            height={960}
                            loading="lazy"
                            className="aspect-4/3 w-full object-cover"
                        />
                        <div className="flex flex-col items-start gap-5">
                            <ul className="grid w-full divide-y divide-border border-y border-border">
                                {audiences.map(({ title, copy }) => (
                                    <li key={title} className="flex flex-col gap-1 py-3">
                                        <h3 className="text-sm font-semibold">{title}</h3>
                                        <p className="text-sm leading-relaxed text-muted-foreground">{copy}</p>
                                    </li>
                                ))}
                            </ul>
                            <a href="#features" className={cn(buttonVariants({ size: 'lg' }), 'rounded-full')}>
                                See all features <ArrowRight aria-hidden="true" />
                            </a>
                        </div>
                    </div>
                </Reveal>
            </section>

            <FeatureShowcase />
            <FeaturesSection />
            <ProductTour />
            <PricingSection />
            <ContactSection />
        </PublicLayout>
    );
}
