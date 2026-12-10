import { ArrowUpRight, CalendarDays, KeyRound, ReceiptText } from 'lucide-react';

import { Reveal } from '@/components/public/reveal';
import { editorialHeading, publicWidth } from '@/components/public/public-styles';
import { cn } from '@/lib/utils';

import apartment from '../../../images/roommah-apartment.webp';
import villa from '../../../images/roommah-blue-hour.webp';
import highlands from '../../../images/roommah-highlands.webp';
import terrace from '../../../images/roommah-terrace.webp';

const features = [
    {
        href: '#reservations',
        Icon: CalendarDays,
        image: apartment,
        title: 'Reservations & rates',
        description: 'See availability across units.',
    },
    {
        href: '#guest-arrivals',
        Icon: KeyRound,
        image: terrace,
        title: 'Guest arrivals',
        description: 'Share pre-check-in, directions and access details in one private link.',
    },
    {
        href: '#owner-accounting',
        Icon: ReceiptText,
        image: villa,
        title: 'Owner accounting',
        description: 'Trace revenue, fees and payouts.',
    },
];

export function FeatureShowcase() {
    return (
        <section
            aria-labelledby="feature-showcase-title"
            className="brand-paper marketing-home-blue bg-background pt-14 pb-10 text-foreground sm:pt-24 sm:pb-14"
        >
            <Reveal className={cn(publicWidth, 'flex flex-col gap-6 sm:gap-9')}>
                <h2 id="feature-showcase-title" className={cn(editorialHeading, 'text-center uppercase')}>
                    <span className="text-primary">Featured</span> workflows
                </h2>

                <div className="relative isolate grid gap-[clamp(1.5rem,4.5vw,4.5rem)] bg-(--home-shade) p-[clamp(1.25rem,5vw,4.5rem)] text-(--home-light) [--ring:var(--home-light)]">
                    <img
                        src={highlands}
                        alt=""
                        width={1600}
                        height={1067}
                        loading="lazy"
                        className="absolute inset-0 -z-10 size-full object-cover object-[center_58%]"
                    />
                    <div
                        aria-hidden="true"
                        className="pointer-events-none absolute inset-0 -z-10 bg-(image:--feature-scrim)"
                    />
                    <div className="mx-auto flex max-w-2xl flex-col items-center gap-3 text-center">
                        <h3 className={cn(editorialHeading, 'text-[clamp(2.35rem,4.7vw,4.75rem)] leading-[0.98]')}>
                            A stay, from start to finish.
                        </h3>
                        <p className="text-sm sm:text-base">
                            Book the unit, welcome the guest, then close out the stay.
                        </p>
                    </div>
                    <ul className="mx-auto grid w-full max-w-5xl gap-3 md:grid-cols-[1fr_1.3fr_1fr] md:items-end md:gap-5">
                        {features.map(({ href, Icon, image, title, description }) => (
                            <li key={href} className="group">
                                <a href={href} className="flex min-h-full bg-card text-foreground md:flex-col">
                                    <img
                                        src={image}
                                        alt=""
                                        width={480}
                                        height={320}
                                        loading="lazy"
                                        className="min-h-25 w-24 object-cover transition duration-300 group-hover:brightness-110 motion-reduce:transition-none md:aspect-3/2 md:w-full md:group-[&:nth-child(2)]:aspect-4/3"
                                    />
                                    <div className="flex min-w-0 flex-1 flex-col justify-center gap-1 p-3 sm:p-4">
                                        <div className="flex items-start justify-between gap-2">
                                            <h4 className="flex items-start gap-2 text-sm font-semibold underline-offset-4 group-hover:underline sm:text-base">
                                                <Icon
                                                    className="mt-0.5 hidden size-4 shrink-0 text-primary sm:block"
                                                    aria-hidden="true"
                                                />
                                                {title}
                                            </h4>
                                            <ArrowUpRight
                                                className="mt-0.5 size-4 shrink-0 text-primary"
                                                aria-hidden="true"
                                            />
                                        </div>
                                        <p className="text-xs leading-relaxed text-muted-foreground sm:text-sm">
                                            {description}
                                        </p>
                                    </div>
                                </a>
                            </li>
                        ))}
                    </ul>
                </div>
            </Reveal>
        </section>
    );
}
