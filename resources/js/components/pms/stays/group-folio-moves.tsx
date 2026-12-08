import { Form } from '@inertiajs/react';
import { useState } from 'react';

import type { RoutingFolio } from '@/components/pms/stays/group-folio-routing';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';

function folioLabel(folio: RoutingFolio) {
    const kind = folio.master_stay_group_id ? 'Master' : folio.stay_id ? 'Unit' : 'Third party';
    return `${kind} · ${folio.number}${folio.payer ? ` · ${folio.payer}` : ''}`;
}

const selectClass = 'h-9 rounded-md border border-input bg-background px-2';

function Errors({ errors }: { errors: Record<string, string> }) {
    return Object.values(errors).map((error) => (
        <p role="alert" className="text-sm text-destructive-foreground" key={error}>
            {error}
        </p>
    ));
}

export type ScheduledMoveStay = {
    stay_id: number;
    reference: string;
    unit_name: string;
    nights_count: number;
    room_total: string;
};

export function MoveGroupCharges({
    url,
    folios,
    scheduledStays = [],
}: {
    url: string;
    folios: RoutingFolio[];
    scheduledStays?: ScheduledMoveStay[];
}) {
    const open = folios.filter((folio) => folio.status === 'open');
    const [target, setTarget] = useState(() => String(open[0]?.id ?? ''));
    const [choices, setChoices] = useState<Record<number, '' | 'room' | 'all'>>({});
    const sources = open.filter((folio) => String(folio.id) !== target && folio.movable_line_ids.length > 0);
    if (open.length < 2) return null;

    const targetFolio = open.find((folio) => String(folio.id) === target);
    const targetName = targetFolio ? folioLabel(targetFolio) : 'selected folio';
    const schedules = Object.entries(choices)
        .filter(([, scope]) => scope === 'room' || scope === 'all')
        .map(([stayId, scope]) => ({ stay_id: Number(stayId), scope }));
    const hasChoices = sources.length > 0 || scheduledStays.length > 0;

    return (
        <Card>
            <CardHeader>
                <CardTitle>Move charges</CardTitle>
                <CardDescription>
                    Charges move now with their taxes and discount. Scheduled choices update future routing rules until
                    changed. Payments never move.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <Form
                    action={url}
                    method="post"
                    className="grid gap-4"
                    transform={(data) => ({ ...data, schedules })}
                    onSuccess={() => setChoices({})}
                >
                    {({ processing, errors }) => (
                        <>
                            <label className="grid max-w-md gap-1.5 text-sm">
                                Move to
                                <select
                                    name="target_folio_id"
                                    className={selectClass}
                                    value={target}
                                    onChange={(e) => setTarget(e.target.value)}
                                >
                                    {open.map((folio) => (
                                        <option key={folio.id} value={folio.id}>
                                            {folioLabel(folio)}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            {sources.length === 0 && (
                                <p className="text-sm text-muted-foreground">
                                    No other open folio has posted charges to move.
                                </p>
                            )}
                            {sources.map((folio) => (
                                <fieldset key={folio.id} className="grid gap-1.5">
                                    <legend className="text-sm font-medium">{folioLabel(folio)}</legend>
                                    {folio.lines
                                        .filter((line) => folio.movable_line_ids.includes(line.id))
                                        .map((line) => (
                                            <label key={line.id} className="flex items-center gap-2 text-sm">
                                                <input type="checkbox" name="line_ids[]" value={line.id} />
                                                <span>{line.posting_date}</span>
                                                <span className="flex-1">{line.description}</span>
                                                <span className="tabular-nums">{line.amount}</span>
                                            </label>
                                        ))}
                                </fieldset>
                            ))}
                            {scheduledStays.length > 0 && (
                                <fieldset className="grid gap-2">
                                    <legend className="text-sm font-medium">Scheduled · not charged yet</legend>
                                    {scheduledStays.map((stay) => (
                                        <label
                                            key={stay.stay_id}
                                            className="flex flex-wrap items-center justify-between gap-2 rounded-md border p-2 text-sm"
                                        >
                                            <span>
                                                {stay.unit_name || stay.reference} · {stay.nights_count}{' '}
                                                {stay.nights_count === 1 ? 'night' : 'nights'} · {stay.room_total}
                                            </span>
                                            <select
                                                className={selectClass}
                                                aria-label={`Scheduled charges for ${stay.unit_name || stay.reference}`}
                                                value={choices[stay.stay_id] ?? ''}
                                                onChange={(e) =>
                                                    setChoices((prev) => ({
                                                        ...prev,
                                                        [stay.stay_id]: e.target.value as '' | 'room' | 'all',
                                                    }))
                                                }
                                            >
                                                <option value="">Keep current routing</option>
                                                <option value="room">Charge room nights to {targetName}</option>
                                                <option value="all">Charge everything to {targetName}</option>
                                            </select>
                                        </label>
                                    ))}
                                </fieldset>
                            )}
                            <Errors errors={errors} />
                            <Button className="w-fit" loading={processing} disabled={!hasChoices}>
                                Move charges
                            </Button>
                        </>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}

export function SplitGroupCharge({
    url,
    line,
    folios,
}: {
    url: string;
    line: RoutingFolio['lines'][number];
    folios: RoutingFolio[];
}) {
    const open = folios.filter((folio) => folio.status === 'open');
    const [key, setKey] = useState(() => crypto.randomUUID());
    const [parts, setParts] = useState(2);
    const entered = (Number(line.unit_amount) * line.quantity).toFixed(2);

    return (
        <details className="text-sm">
            <summary className="cursor-pointer text-muted-foreground">Split</summary>
            <Form
                action={url}
                method="post"
                className="mt-2 grid gap-2"
                transform={(data) => ({
                    key,
                    parts: Array.from({ length: parts }, (_, i) => ({
                        folio_id: Number(data[`folio_${i}`]),
                        amount: String(data[`amount_${i}`] ?? ''),
                    })),
                })}
                onSuccess={() => setKey(crypto.randomUUID())}
            >
                {({ processing, errors }) => (
                    <>
                        <p className="text-muted-foreground">The parts must add up to {entered}.</p>
                        {Array.from({ length: parts }, (_, i) => (
                            <div key={i} className="flex gap-2">
                                <select
                                    name={`folio_${i}`}
                                    className={selectClass}
                                    aria-label={`Folio for part ${i + 1}`}
                                >
                                    {open.map((folio) => (
                                        <option key={folio.id} value={folio.id}>
                                            {folioLabel(folio)}
                                        </option>
                                    ))}
                                </select>
                                <Input
                                    name={`amount_${i}`}
                                    type="number"
                                    min="0.01"
                                    step="0.01"
                                    required
                                    aria-label={`Amount for part ${i + 1}`}
                                    className="w-32"
                                />
                            </div>
                        ))}
                        <div className="flex gap-2">
                            {parts < 20 && (
                                <Button type="button" variant="outline" size="sm" onClick={() => setParts(parts + 1)}>
                                    Add part
                                </Button>
                            )}
                            <Button size="sm" loading={processing}>
                                Split charge
                            </Button>
                        </div>
                        <Errors errors={errors} />
                    </>
                )}
            </Form>
        </details>
    );
}
