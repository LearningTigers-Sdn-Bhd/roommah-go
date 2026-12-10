import { Head, Link } from '@inertiajs/react';
import { Store } from 'lucide-react';

import { AdminOtaRow, HostOtaRow, type OtaItem, type OtaOption } from '@/components/pms/channels/ota-checklist-rows';
import { PropertyShell } from '@/components/pms/admin/property/shell';
import type { Shell } from '@/components/pms/admin/property/types';
import { EmptyState } from '@/components/pms/empty-state';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    property: { code: string; name: string };
    items: OtaItem[];
    options: OtaOption[];
    admin: boolean;
    shell?: Shell;
};

export default function OTAChecklist({ property, items, options, admin, shell }: Props) {
    const root = admin ? `/admin/properties/${property.code}` : `/p/${property.code}/settings`;
    const rows = options.filter((option) => !admin || items.some((item) => item.channel_code === option.value));
    const list = (
        <ul className="divide-y overflow-hidden rounded-xl border bg-card shadow-xs/5">
            {rows.map((option) => {
                const item = items.find((entry) => entry.channel_code === option.value);
                const action = `${root}/ota-checklist/${option.value}`;
                return admin && item ? (
                    <AdminOtaRow key={option.value} option={option} item={item} action={action} />
                ) : (
                    <HostOtaRow key={option.value} option={option} item={item} action={action} />
                );
            })}
        </ul>
    );
    const body = (
        <>
            <p className="text-sm text-muted-foreground">
                {admin
                    ? 'Channels the owner asked to connect. Mark each one processed once you have checked it in Channex.'
                    : `${property.name} · Track the channels you connect in Channex.`}
            </p>
            {admin && rows.length === 0 ? (
                <EmptyState
                    icon={Store}
                    title="No channels requested yet"
                    description="When the owner adds Airbnb, Booking.com or another channel to their checklist, it shows up here for you to verify."
                />
            ) : (
                list
            )}
        </>
    );
    if (admin && shell) {
        return (
            <PropertyShell shell={shell} tab="ota">
                {body}
            </PropertyShell>
        );
    }
    return (
        <AppLayout title="OTA connection checklist">
            <Head title="OTA connection checklist" />
            <Link href={`${root}/property`} className="self-start text-sm underline">
                Property settings
            </Link>
            {body}
        </AppLayout>
    );
}
