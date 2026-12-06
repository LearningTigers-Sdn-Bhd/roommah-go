import { Head, Link } from '@inertiajs/react';
import { ArrowRight, CalendarDays, ClipboardCheck, ReceiptText } from 'lucide-react';

import { buttonVariants } from '@/components/ui/button';
import { PublicLayout } from '@/layouts/public-layout';

const work = [
    { Icon: CalendarDays, label: 'Arrival today', detail: 'Riverfront Studio · Check-in 3:00 pm' },
    { Icon: ClipboardCheck, label: 'Turnover to assign', detail: 'Family Suite · Ready by 2:30 pm' },
    { Icon: ReceiptText, label: 'Owner statement due', detail: 'Courtyard Loft · Review last month' },
];

export default function Welcome() {
    return (
        <PublicLayout>
            <Head title="Roommah · Short-term rental management">
                <meta
                    name="description"
                    content="Manage stays, turnovers and owner statements for short-term rentals in Malaysia and Southeast Asia."
                />
            </Head>
            <section className="grid items-center gap-10 lg:grid-cols-2 lg:gap-16">
                <div className="flex max-w-2xl flex-col gap-5">
                    <h1 className="text-4xl font-semibold tracking-tight sm:text-6xl">
                        From guest arrival to owner payout.
                    </h1>
                    <p className="max-w-xl text-lg leading-relaxed text-muted-foreground">
                        Manage bookings, cleaning, guest arrivals and owner statements for homestays, serviced
                        apartments and vacation rentals across Malaysia and Southeast Asia.
                    </p>
                    <div className="flex flex-wrap gap-3">
                        <Link href="/contact" className={buttonVariants({ size: 'lg' })}>
                            Talk to us <ArrowRight className="size-4" aria-hidden="true" />
                        </Link>
                        <Link href="/features" className={buttonVariants({ size: 'lg', variant: 'outline' })}>
                            Explore features
                        </Link>
                    </div>
                </div>
                <div className="rounded-2xl border bg-muted/40 p-5 sm:p-8">
                    <section
                        aria-label="Sample daily operations"
                        className="flex flex-col gap-4 rounded-xl border bg-card p-5 shadow-sm"
                    >
                        <div>
                            <h2 className="font-semibold">Today at Quay Suites</h2>
                            <p className="text-sm text-muted-foreground">Arrivals, departures and team tasks</p>
                        </div>
                        {work.map(({ Icon, label, detail }) => (
                            <div key={label} className="flex items-center gap-3 rounded-lg border p-3">
                                <div className="rounded-lg bg-primary/10 p-2 text-primary">
                                    <Icon className="size-5" aria-hidden="true" />
                                </div>
                                <div>
                                    <p className="text-sm font-medium">{label}</p>
                                    <p className="text-sm text-muted-foreground">{detail}</p>
                                </div>
                            </div>
                        ))}
                    </section>
                </div>
            </section>
            <section className="grid gap-5 border-t pt-8 md:grid-cols-3">
                <div className="flex flex-col gap-2">
                    <h2 className="font-semibold">Find the next arrival</h2>
                    <p className="text-sm leading-relaxed text-muted-foreground">
                        See bookings and availability across apartments or homes in one calendar.
                    </p>
                </div>
                <div className="flex flex-col gap-2">
                    <h2 className="font-semibold">Hand off turnovers</h2>
                    <p className="text-sm leading-relaxed text-muted-foreground">
                        Assign cleaning after checkout and share arrival details with the next guest.
                    </p>
                </div>
                <div className="flex flex-col gap-2">
                    <h2 className="font-semibold">Show owners their share</h2>
                    <p className="text-sm leading-relaxed text-muted-foreground">
                        Issue statements from recorded stays, fees and costs for each unit.
                    </p>
                </div>
            </section>
        </PublicLayout>
    );
}
