import { Head, Link } from '@inertiajs/react';
import { CalendarDays, ClipboardCheck, DoorOpen, ReceiptText } from 'lucide-react';

import { buttonVariants } from '@/components/ui/button';
import { PublicLayout } from '@/layouts/public-layout';

const features = [
    {
        Icon: CalendarDays,
        title: 'Bookings and availability',
        text: 'See arrivals, departures and booked nights by unit. Update rates and block dates from the same calendar, and connect supported channels through Channex.',
    },
    {
        Icon: ClipboardCheck,
        title: 'Turnovers and guest requests',
        text: 'Turn a checkout into a cleaning task. Assign it to your team and track requests for clean towels, repairs or a late checkout.',
    },
    {
        Icon: DoorOpen,
        title: 'Guest arrivals',
        text: 'Give guests a private link for pre-check-in and arrival instructions. Send time-limited access codes for supported connected locks.',
    },
    {
        Icon: ReceiptText,
        title: 'Owner statements',
        text: 'Track each unit’s revenue, fees and expenses. Set ownership shares and issue monthly statements with a breakdown each owner can follow.',
    },
];

export default function Features() {
    return (
        <PublicLayout>
            <Head title="Features for short-term rental hosts" />
            <section className="flex max-w-3xl flex-col gap-4">
                <h1 className="text-4xl font-semibold tracking-tight sm:text-5xl">Run the work between bookings.</h1>
                <p className="text-lg text-muted-foreground">
                    See what needs doing today across the units you host and the properties you manage.
                </p>
            </section>
            <div className="grid gap-5 md:grid-cols-2">
                {features.map(({ Icon, title, text }) => (
                    <section key={title} className="flex flex-col gap-3 rounded-2xl border bg-card p-6">
                        <Icon className="size-6 text-primary" aria-hidden="true" />
                        <h2 className="text-xl font-semibold tracking-tight">{title}</h2>
                        <p className="leading-relaxed text-muted-foreground">{text}</p>
                    </section>
                ))}
            </div>
            <Link href="/contact" className={buttonVariants({ className: 'self-start' })}>
                Talk to us about your setup
            </Link>
        </PublicLayout>
    );
}
