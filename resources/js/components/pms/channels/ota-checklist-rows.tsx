import { Form } from '@inertiajs/react';
import { Store } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type OtaItem = {
    channel_code: string;
    status: 'requested' | 'host_connected' | 'verified';
    notes: string | null;
};
export type OtaOption = { value: string; label: string };

const statuses = [
    { value: 'requested', label: 'Requested' },
    { value: 'host_connected', label: 'Connected in Channex' },
];

const statusTone = {
    requested: { label: 'Requested', dot: 'bg-warning' },
    host_connected: { label: 'Connected in Channex', dot: 'bg-info' },
    verified: { label: 'Verified', dot: 'bg-success' },
};

export function OtaStatus({ status }: { status: OtaItem['status'] }) {
    const tone = statusTone[status];
    return (
        <span className="inline-flex items-center gap-1.5 text-sm">
            <span aria-hidden className={'size-2 rounded-full ' + tone.dot} />
            {tone.label}
        </span>
    );
}

function Initial({ name }: { name: string }) {
    return (
        <span aria-hidden className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary">
            <Store className="size-4.5" />
            <span className="sr-only">{name}</span>
        </span>
    );
}

// What the platform admin sees: one row per requested channel, with a way to mark a connection as checked.
export function AdminOtaRow({ option, item, action }: { option: OtaOption; item: OtaItem; action: string }) {
    return (
        <li className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3.5 sm:px-5">
            <Initial name={option.label} />
            <div className="grid min-w-0 flex-1 gap-0.5">
                <span className="font-medium">{option.label}</span>
                {item.notes ? (
                    <span className="text-sm whitespace-pre-wrap text-muted-foreground">{item.notes}</span>
                ) : (
                    <span className="text-sm text-muted-foreground">No connection notes.</span>
                )}
            </div>
            <OtaStatus status={item.status} />
            {item.status === 'host_connected' && (
                <Form action={action} method="put">
                    {({ processing }) => (
                        <Button type="submit" size="lg" className="sm:h-10" loading={processing}>
                            Mark processed
                        </Button>
                    )}
                </Form>
            )}
        </li>
    );
}

// What the property owner sees: status and notes they can change until the platform verifies the channel.
export function HostOtaRow({ option, item, action }: { option: OtaOption; item?: OtaItem; action: string }) {
    if (item?.status === 'verified') {
        return (
            <li className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3.5 sm:px-5">
                <Initial name={option.label} />
                <div className="grid min-w-0 flex-1 gap-0.5">
                    <span className="font-medium">{option.label}</span>
                    {item.notes && (
                        <span className="text-sm whitespace-pre-wrap text-muted-foreground">{item.notes}</span>
                    )}
                </div>
                <OtaStatus status="verified" />
            </li>
        );
    }
    return (
        <li className="px-4 py-4 sm:px-5">
            <Form
                action={action}
                method="put"
                className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,2fr)_auto] sm:items-end"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="flex items-center gap-3 sm:col-span-3">
                            <Initial name={option.label} />
                            <span className="font-medium">{option.label}</span>
                        </div>
                        <div className="grid gap-1.5">
                            <Label htmlFor={`ota-${option.value}`}>Status</Label>
                            <Select name="status" defaultValue={item?.status ?? 'requested'} items={statuses}>
                                <SelectTrigger id={`ota-${option.value}`}>
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectPopup>
                                    {statuses.map((status) => (
                                        <SelectItem key={status.value} value={status.value}>
                                            {status.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                        </div>
                        <div className="grid gap-1.5">
                            <Label htmlFor={`notes-${option.value}`}>Connection notes</Label>
                            <textarea
                                id={`notes-${option.value}`}
                                name="notes"
                                rows={1}
                                maxLength={500}
                                defaultValue={item?.notes ?? ''}
                                className="min-h-9 rounded-lg border bg-background px-3 py-2 text-sm outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/24"
                            />
                        </div>
                        <Button type="submit" variant="outline" loading={processing}>
                            {item ? 'Save status' : 'Add to checklist'}
                        </Button>
                        {(errors.status || errors.notes) && (
                            <p role="alert" className="text-sm text-destructive sm:col-span-3">
                                {errors.status || errors.notes}
                            </p>
                        )}
                    </>
                )}
            </Form>
        </li>
    );
}
