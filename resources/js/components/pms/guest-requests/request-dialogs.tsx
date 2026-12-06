import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { type Choice, RequestDetails, RequestErrors, RequestSelect } from '@/components/pms/guest-requests/fields';
import { Button } from '@/components/ui/button';
import { Dialog, DialogPopup, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';

type ChoiceProps = { types: Choice[]; sources: Choice[]; units: Choice[]; stays: Choice[] };

export function NewRequest({ url, types, sources, units, stays }: ChoiceProps & { url: string }) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button size="sm" />}>New request</DialogTrigger>
            <DialogPopup className="gap-3 p-6">
                <DialogTitle>New guest request</DialogTitle>
                <Form method="post" action={url} onSuccess={() => setOpen(false)} className="grid gap-3">
                    {({ errors, processing }) => (
                        <>
                            <RequestSelect name="stay_id" label="Stay" options={stays} />
                            <RequestSelect name="unit_id" label="Unit" options={units} />
                            <RequestSelect name="type" label="Request type" options={types} value={types[0]?.value} />
                            <RequestSelect name="source" label="Source" options={sources} value={sources[0]?.value} />
                            <RequestDetails />
                            <RequestErrors errors={errors} />
                            <Button type="submit" loading={processing}>
                                Open request
                            </Button>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}

type RequestAction = 'assign' | 'start' | 'resolve' | 'cancel' | 'reopen';

export function RequestActionDialog({
    url,
    actions,
    staff,
    assigned,
}: {
    url: string;
    actions: RequestAction[];
    staff: Choice[];
    assigned: number | null;
}) {
    const [open, setOpen] = useState(false);
    const [action, setAction] = useState<RequestAction>(actions[0]);
    const [unassign, setUnassign] = useState(false);
    return (
        <Dialog
            open={open}
            onOpenChange={(value) => {
                setOpen(value);
                if (value) {
                    setAction(actions[0]);
                    setUnassign(assigned === null);
                }
            }}
        >
            <DialogTrigger render={<Button size="sm" variant="outline" />}>Update</DialogTrigger>
            <DialogPopup className="gap-3 p-6">
                <DialogTitle>Update guest request</DialogTitle>
                <Form method="put" action={url} onSuccess={() => setOpen(false)} className="grid gap-3">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-wrap gap-2" role="group" aria-label="Request action">
                                {actions.map((item) => (
                                    <Button
                                        key={item}
                                        type="button"
                                        size="sm"
                                        variant={item === action ? 'default' : 'outline'}
                                        aria-pressed={item === action}
                                        onClick={() => setAction(item)}
                                        className="capitalize"
                                    >
                                        {item}
                                    </Button>
                                ))}
                            </div>
                            <input type="hidden" name="action" value={action} />
                            {action === 'assign' && (
                                <>
                                    <Label className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={unassign}
                                            onChange={(e) => setUnassign(e.target.checked)}
                                        />{' '}
                                        Unassign
                                    </Label>
                                    {!unassign && (
                                        <RequestSelect
                                            name="assigned_to"
                                            label="Assign to"
                                            options={staff}
                                            value={assigned?.toString()}
                                        />
                                    )}
                                </>
                            )}
                            {(action === 'resolve' || action === 'cancel') && (
                                <div className="grid gap-1">
                                    <Label htmlFor="note">
                                        {action === 'cancel' ? 'Cancellation reason' : 'Resolution note'}
                                    </Label>
                                    <textarea
                                        className="min-h-20 rounded-lg border border-input bg-background px-3 py-2 text-sm"
                                        id="note"
                                        name="note"
                                        maxLength={500}
                                        required={action === 'cancel'}
                                        rows={3}
                                    />
                                </div>
                            )}
                            <RequestErrors errors={errors} />
                            <Button type="submit" loading={processing}>
                                Save
                            </Button>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
