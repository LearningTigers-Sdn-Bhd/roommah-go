import { Tabs } from '@base-ui/react/tabs';
import { CalendarDays, ClipboardCheck, DoorOpen, House, ReceiptText } from 'lucide-react';

import { Reveal } from '@/components/public/reveal';
import { publicWidth } from '@/components/public/public-styles';
import { cn } from '@/lib/utils';

const stops = [
    {
        id: 'calendar',
        label: 'Bookings',
        Icon: CalendarDays,
        title: 'See the whole week in one place.',
        copy: 'Check availability across units, catch arrivals and departures, and see which nights are blocked for owners.',
    },
    {
        id: 'arrivals',
        label: 'Guest arrivals',
        Icon: DoorOpen,
        title: 'Give guests a clear way in.',
        copy: 'Send a private pre-check-in link, share arrival instructions and deliver timed codes for supported connected locks.',
    },
    {
        id: 'turnovers',
        label: 'Turnovers',
        Icon: ClipboardCheck,
        title: 'Make the handoff at checkout.',
        copy: 'Assign the clean, track when the unit is ready, and keep guest requests with the team handling the stay.',
    },
    {
        id: 'owners',
        label: 'Owner statements',
        Icon: ReceiptText,
        title: 'Show exactly what owners earned.',
        copy: 'Review recorded revenue, fees and expenses by unit. Issue statements and share them through the owner portal.',
    },
] as const;

const reservations = [
    { unit: 'Riverfront', name: 'Aisha R.', column: '1 / 4', tone: 'bg-secondary text-secondary-foreground' },
    { unit: 'Courtyard', name: 'Owner block', column: '3 / 7', tone: 'bg-muted text-muted-foreground' },
    { unit: 'Family Suite', name: 'Daniel T.', column: '2 / 6', tone: 'bg-primary text-primary-foreground' },
];

function BookingPreview() {
    return (
        <div className="flex flex-col gap-3">
            <p className="font-semibold">
                Stay calendar <span className="ml-1 text-xs font-normal text-muted-foreground">8–14 Jun</span>
            </p>
            <div className="grid grid-cols-[4.5rem_1fr] items-center gap-x-2 gap-y-2.5 text-xs sm:grid-cols-[6rem_1fr]">
                <span />
                <div className="grid grid-cols-7 text-center text-muted-foreground">
                    {['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'].map((day) => (
                        <span key={day} aria-label={day}>
                            {day[0]}
                        </span>
                    ))}
                </div>
                {reservations.map(({ unit, name, column, tone }) => (
                    <div key={unit} className="contents">
                        <span className="font-medium">{unit}</span>
                        <div className="grid grid-cols-7 rounded-md bg-background p-0.5">
                            <span
                                className={'truncate rounded px-1.5 py-2 font-medium ' + tone}
                                style={{ gridColumn: column }}
                            >
                                {name}
                            </span>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
}

const queues = {
    arrivals: {
        title: 'Arrival checklist',
        rows: [
            ['Riverfront Studio', 'Pre-check-in received', '3:00 pm'],
            ['Family Suite', 'Arrival details sent', '4:30 pm'],
            ['Courtyard Loft', 'Pre-check-in pending', '6:00 pm'],
        ],
    },
    turnovers: {
        title: 'Turnover board',
        rows: [
            ['Courtyard Loft', 'Inspected by Nadia', 'Ready'],
            ['Riverfront Studio', 'Assigned to Mei', 'In progress'],
            ['Family Suite', 'Due before 2:30 pm', 'To assign'],
        ],
    },
};

function QueuePreview({ kind }: { kind: keyof typeof queues }) {
    const { title, rows } = queues[kind];

    return (
        <div className="flex flex-col gap-3">
            <p className="font-semibold">{title}</p>
            <ul className="divide-y divide-border rounded-lg bg-background px-3">
                {rows.map(([unit, note, status]) => (
                    <li
                        key={unit}
                        className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 py-2.5 text-xs"
                    >
                        <div className="flex flex-col gap-0.5">
                            <span className="font-medium">{unit}</span>
                            <span className="text-muted-foreground">{note}</span>
                        </div>
                        <span className="rounded-md bg-secondary px-2 py-1 text-secondary-foreground">{status}</span>
                    </li>
                ))}
            </ul>
        </div>
    );
}

function OwnerPreview() {
    return (
        <div className="flex flex-col gap-3">
            <p className="font-semibold">
                Owner statement{' '}
                <span className="ml-1 text-xs font-normal text-muted-foreground">May · Riverfront Studio</span>
            </p>
            <dl className="grid grid-cols-[1fr_auto] gap-x-2 gap-y-2 rounded-lg bg-background p-3 text-xs tabular-nums">
                <dt>Stay revenue</dt>
                <dd>RM 4,800.00</dd>
                <dt>Fees and expenses</dt>
                <dd>− RM 960.00</dd>
                <dt className="border-t border-border pt-2 font-semibold text-primary">Owner payout</dt>
                <dd className="border-t border-border pt-2 font-semibold text-primary">RM 3,840.00</dd>
            </dl>
        </div>
    );
}

const previews = {
    calendar: <BookingPreview />,
    arrivals: <QueuePreview kind="arrivals" />,
    turnovers: <QueuePreview kind="turnovers" />,
    owners: <OwnerPreview />,
};

export function ProductTour() {
    return (
        <section
            id="product-tour"
            aria-labelledby="product-tour-title"
            className="border-y border-border bg-background bg-(image:--tour-surface) py-16 sm:py-24"
        >
            <Reveal className={cn(publicWidth, 'flex flex-col gap-8')}>
                <div className="flex flex-col items-start gap-3">
                    <p className="text-sm font-semibold text-primary">Interactive product tour</p>
                    <h2
                        id="product-tour-title"
                        className="max-w-4xl text-4xl leading-none font-semibold tracking-tighter sm:text-6xl lg:text-7xl"
                    >
                        A day at Quay Suites.
                    </h2>
                    <p className="max-w-lg text-muted-foreground">
                        Explore four workflows using a sample short-stay portfolio.
                    </p>
                </div>
                <Tabs.Root defaultValue="calendar" className="grid gap-3">
                    <Tabs.List
                        activateOnFocus
                        aria-label="Explore Roommah workflows"
                        className="grid grid-cols-2 gap-2 sm:grid-cols-4"
                    >
                        {stops.map(({ id, Icon, label }) => (
                            <Tabs.Tab
                                key={id}
                                value={id}
                                className="flex min-h-12 cursor-pointer items-center gap-2 rounded-lg border border-border bg-background px-2.5 py-2 text-left text-xs font-medium text-muted-foreground transition-colors hover:bg-secondary focus-visible:outline-2 focus-visible:outline-ring data-active:border-primary data-active:bg-primary data-active:text-primary-foreground sm:px-4 sm:text-sm"
                            >
                                <Icon className="size-4 shrink-0" aria-hidden="true" />
                                {label}
                            </Tabs.Tab>
                        ))}
                    </Tabs.List>
                    {stops.map(({ id, title, copy }) => (
                        <Tabs.Panel
                            key={id}
                            value={id}
                            className="rounded-2xl border border-border bg-card p-4 focus-visible:outline-2 focus-visible:outline-ring sm:p-6 [&[inert]]:hidden"
                        >
                            <Reveal className="grid gap-5 lg:grid-cols-[2fr_3fr] lg:items-center lg:gap-8">
                                <div className="flex flex-col gap-3 lg:p-3">
                                    <h3 className="max-w-sm text-3xl leading-tight font-semibold tracking-tighter sm:text-4xl">
                                        {title}
                                    </h3>
                                    <p className="max-w-sm text-sm leading-relaxed text-muted-foreground">{copy}</p>
                                </div>
                                <div className="overflow-hidden rounded-xl border border-border bg-muted shadow-xl">
                                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-3 py-2.5 text-xs sm:px-4">
                                        <span className="flex items-center gap-2 font-semibold">
                                            <House className="size-3.5 text-primary" aria-hidden="true" /> Quay Suites
                                        </span>
                                        <span className="text-muted-foreground">Sample data</span>
                                    </div>
                                    <div className="min-h-54 p-3 sm:p-4">{previews[id]}</div>
                                </div>
                            </Reveal>
                        </Tabs.Panel>
                    ))}
                </Tabs.Root>
            </Reveal>
        </section>
    );
}
