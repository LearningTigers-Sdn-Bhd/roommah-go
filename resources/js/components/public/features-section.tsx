import { CalendarDays, ClipboardCheck, DoorOpen, Layers3, Network, ReceiptText } from 'lucide-react';

import { Reveal } from '@/components/public/reveal';
import { editorialHeading, publicWidth } from '@/components/public/public-styles';
import { cn } from '@/lib/utils';

const features = [
    {
        Icon: CalendarDays,
        id: 'reservations',
        title: 'Reservations & rates',
        copy: 'See arrivals, departures and booked nights by unit.',
        details: [
            'Unit availability and owner blocks',
            'Rate plans and date restrictions',
            'Booking and guest records',
        ],
    },
    {
        Icon: Network,
        id: 'channels',
        title: 'Channel connections',
        copy: 'Connect supported booking channels through Channex.',
        details: ['Supported OTA connections', 'Reservation revisions', 'Availability and rate updates'],
    },
    {
        Icon: DoorOpen,
        id: 'guest-arrivals',
        title: 'Guest arrivals',
        copy: 'Give each guest a private link for their stay.',
        details: [
            'Pre-check-in and arrival instructions',
            'Time-limited codes for supported locks',
            'Stay details and guest requests',
        ],
    },
    {
        Icon: ClipboardCheck,
        id: 'housekeeping',
        title: 'Housekeeping',
        copy: 'Give the next person a clear handoff after checkout.',
        details: ['Turnover tasks and assignments', 'Readiness and inspections', 'Service requests for in-house stays'],
    },
    {
        Icon: ReceiptText,
        id: 'owner-accounting',
        title: 'Owner accounting',
        copy: 'Trace the figures behind each unit’s payout.',
        details: [
            'Recorded revenue, fees and expenses',
            'Ownership shares and issued statements',
            'Owner portal access and PDFs',
        ],
    },
    {
        Icon: Layers3,
        id: 'portfolio',
        title: 'Portfolio operations',
        copy: 'See how your properties are running from a group workspace.',
        details: ['Cross-property dashboard', 'Group reservation timeline', 'Portfolio reports and forecasts'],
    },
];

export function FeaturesSection() {
    return (
        <section
            id="features"
            aria-labelledby="capabilities-title"
            className="brand-paper marketing-home-blue bg-background pb-14 text-foreground sm:pb-24"
        >
            <Reveal className={cn(publicWidth, 'grid gap-7 border-t border-border pt-10 sm:gap-9 sm:pt-14')}>
                <div className="flex flex-col gap-3">
                    <h2 id="capabilities-title" className={editorialHeading}>
                        One workspace for every handoff.
                    </h2>
                    <p className="max-w-xl text-muted-foreground">
                        Follow the work from the first booking to the owner statement, whether you run one property or a
                        whole group.
                    </p>
                </div>
                <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
                    {features.map(({ id, Icon, title, copy, details }) => (
                        <article
                            id={id}
                            key={id}
                            tabIndex={-1}
                            className="flex scroll-mt-6 flex-col gap-4 rounded-xl border border-border bg-card p-5 target:border-primary sm:p-6"
                        >
                            <Icon className="size-6 text-primary" aria-hidden="true" />
                            <div className="flex flex-col gap-2">
                                <h3 className="text-xl font-semibold tracking-tight">{title}</h3>
                                <p className="text-sm text-muted-foreground">{copy}</p>
                            </div>
                            <ul className="mt-auto grid gap-2 border-t border-border pt-4 text-sm">
                                {details.map((detail) => (
                                    <li
                                        key={detail}
                                        className="flex items-baseline gap-2 before:size-1.5 before:shrink-0 before:rounded-full before:bg-primary"
                                    >
                                        {detail}
                                    </li>
                                ))}
                            </ul>
                        </article>
                    ))}
                </div>
            </Reveal>
        </section>
    );
}
