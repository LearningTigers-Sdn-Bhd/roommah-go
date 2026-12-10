import { Head, Link, router, usePage } from '@inertiajs/react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useState } from 'react';

import { addDaysISO } from '@/components/pms/calendar/calendar-types';
import {
    ActivityParticipantsDialog,
    type ActivitySlot,
} from '@/components/pms/facilities/activity-participants-dialog';
import { ActivityRunSheet, type ActivitySheet } from '@/components/pms/facilities/activity-run-sheet';
import { ActivityWeekBoard } from '@/components/pms/facilities/activity-week-board';
import { buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    sheet: ActivitySheet;
    view: 'week' | 'day';
    businessDate: string;
    canAssign: boolean;
    canReport: boolean;
    urls: { index: string; report: string };
};

export default function ActivitiesPage({ sheet, view, businessDate, canAssign, canReport, urls }: Props) {
    const [selectedSlot, setSelectedSlot] = useState<ActivitySlot | null>(null);
    const page = usePage<{ errors?: Record<string, string> }>();
    const actionError = page.props.errors?.facility;

    function assign(slot: ActivitySlot, guideId: number | null, boatId: number | null) {
        router.put(
            `${urls.index}/${slot.facilityId}/crew`,
            {
                date: slot.date,
                starts_at: slot.startsAt,
                ends_at: slot.endsAt,
                facility_guide_id: guideId,
                facility_boat_id: boatId,
            },
            { preserveScroll: true },
        );
    }

    const step = view === 'week' ? 7 : 1;
    const unit = view === 'week' ? 'week' : 'day';
    const link = (date: string, to: string = view) => `${urls.index}?view=${to}&date=${date}`;
    const prevDate = addDaysISO(sheet.date, -step);
    const nextDate = addDaysISO(sheet.date, step);

    return (
        <AppLayout
            title="Activity calendar"
            actions={
                canReport ? (
                    <Link
                        href={`${urls.report}?tab=activities&from=${sheet.from}&to=${sheet.to}`}
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        Open full report
                    </Link>
                ) : undefined
            }
        >
            <Head title={`Activity calendar · ${sheet.date}`} />
            <div className="flex flex-wrap items-center gap-2">
                <Link
                    href={link(prevDate)}
                    aria-label={`Previous ${unit}`}
                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                >
                    <ChevronLeft className="size-4" aria-hidden="true" />
                </Link>
                <Input
                    type="date"
                    aria-label="Date"
                    value={sheet.date}
                    className="w-44"
                    onChange={(e) => e.target.value && router.get(urls.index, { view, date: e.target.value })}
                />
                <Link
                    href={link(nextDate)}
                    aria-label={`Next ${unit}`}
                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                >
                    <ChevronRight className="size-4" aria-hidden="true" />
                </Link>
                {sheet.date !== businessDate && (
                    <Link href={link(businessDate)} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Today
                    </Link>
                )}
                <nav aria-label="Calendar view" className="ml-auto flex gap-1">
                    {(['week', 'day'] as const).map((option) => (
                        <Link
                            key={option}
                            href={link(sheet.date, option)}
                            aria-current={view === option ? 'page' : undefined}
                            className={buttonVariants({ size: 'sm', variant: view === option ? 'secondary' : 'ghost' })}
                        >
                            {option === 'week' ? 'Week' : 'Day'}
                        </Link>
                    ))}
                </nav>
            </div>
            {actionError && (
                <div
                    role="alert"
                    className="rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-2 text-sm text-destructive"
                >
                    {actionError}
                </div>
            )}
            {view === 'week' ? (
                <ActivityWeekBoard sheet={sheet} businessDate={businessDate} onSelect={setSelectedSlot} />
            ) : (
                <ActivityRunSheet sheet={sheet} canAssign={canAssign} assign={assign} onSelect={setSelectedSlot} />
            )}
            <ActivityParticipantsDialog
                slot={selectedSlot}
                reportUrl={urls.report}
                canReport={canReport}
                onClose={() => setSelectedSlot(null)}
            />
        </AppLayout>
    );
}
