import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

const selectClass = 'h-9 rounded-md border border-input bg-background px-2 text-sm';

export type RoutingFolio = {
    id: number;
    number: string;
    status: string;
    payer: string;
    balance: string;
    stay_id: number | null;
    master_stay_group_id: number | null;
    lines: {
        id: number;
        description: string;
        amount: string;
        posting_date: string;
        unit_amount: string;
        quantity: number;
        source_type: string | null;
        reversal_of_id: number | null;
    }[];
    movable_line_ids: number[];
    undoable_tax_line_ids?: number[];
};
type Person = { id: number; name: string };
type Code = { id: number; code: string; name: string };
type Stay = { id: number; reference: string };
type Rule = {
    id: number;
    stay_id: number | null;
    category: string | null;
    transaction_code_id: number | null;
    target_folio_id: number;
    source: string;
};

type RoutingProps = {
    url: string;
    folios: RoutingFolio[];
    rules: Rule[];
    codes: Code[];
    stays: Stay[];
    canTransfer: boolean;
};

export function GroupFolioRouting({ url, folios, rules, codes, stays, canTransfer }: RoutingProps) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Routing rules</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-4">
                {rules.length === 0 && (
                    <p className="text-sm text-muted-foreground">Charges go to each unit’s folio.</p>
                )}
                {rules.map((rule) => (
                    <div
                        className="flex flex-wrap items-center justify-between gap-2 border-b pb-2 text-sm"
                        key={rule.id}
                    >
                        <span>
                            {stays.find((stay) => stay.id === rule.stay_id)?.reference ?? 'All units'} ·{' '}
                            {codes.find((code) => code.id === rule.transaction_code_id)?.code ??
                                rule.category ??
                                'All charges'}{' '}
                            → {folios.find((folio) => folio.id === rule.target_folio_id)?.number}
                        </span>
                        {canTransfer && rule.source === 'manual' && (
                            <Form action={`${url}/${rule.id}`} method="delete">
                                {({ errors, processing }) => (
                                    <>
                                        <Button variant="outline" size="sm" loading={processing}>
                                            Remove rule
                                        </Button>
                                        {errors.folio && (
                                            <p role="alert" className="text-destructive-foreground">
                                                {errors.folio}
                                            </p>
                                        )}
                                    </>
                                )}
                            </Form>
                        )}
                    </div>
                ))}
                {canTransfer && folios.some((folio) => folio.status === 'open') && (
                    <Form action={url} method="post" className="grid max-w-2xl gap-3 sm:grid-cols-2">
                        {({ errors, processing }) => (
                            <>
                                <label className="grid gap-1.5 text-sm">
                                    Unit
                                    <select name="stay_id" className={selectClass}>
                                        <option value="">All units</option>
                                        {stays.map((stay) => (
                                            <option key={stay.id} value={stay.id}>
                                                {stay.reference}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                                <label className="grid gap-1.5 text-sm">
                                    Target folio
                                    <select name="target_folio_id" className={selectClass} required>
                                        <option value="">Select a folio</option>
                                        {folios
                                            .filter((folio) => folio.status === 'open')
                                            .map((folio) => (
                                                <option key={folio.id} value={folio.id}>
                                                    {folio.number} {folio.payer}
                                                </option>
                                            ))}
                                    </select>
                                </label>
                                <label className="grid gap-1.5 text-sm">
                                    Charge category
                                    <select name="category" className={selectClass}>
                                        <option value="">Any category</option>
                                        {['unit', 'fee', 'cleaning', 'laundry', 'other'].map((category) => (
                                            <option key={category}>{category}</option>
                                        ))}
                                    </select>
                                </label>
                                <label className="grid gap-1.5 text-sm">
                                    Charge code
                                    <select name="transaction_code_id" className={selectClass}>
                                        <option value="">Any code</option>
                                        {codes.map((code) => (
                                            <option key={code.id} value={code.id}>
                                                {code.code} · {code.name}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                                {errors.folio && (
                                    <p role="alert" className="text-sm text-destructive-foreground sm:col-span-2">
                                        {errors.folio}
                                    </p>
                                )}
                                <Button className="w-fit" loading={processing}>
                                    Add routing rule
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </CardContent>
        </Card>
    );
}

export function NewThirdPartyFolio({ url, guests, companies }: { url: string; guests: Person[]; companies: Person[] }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>New third-party folio</CardTitle>
            </CardHeader>
            <CardContent>
                <Form action={url} method="post" className="grid max-w-xl gap-3">
                    {({ errors, processing }) => (
                        <>
                            {[
                                { label: 'Guest payer', name: 'guest_id', people: guests },
                                { label: 'Company payer', name: 'company_id', people: companies },
                            ].map(({ label, name, people }) => (
                                <label className="grid gap-1.5 text-sm" key={name}>
                                    {label}
                                    <select name={name} className={selectClass}>
                                        <option value="">None</option>
                                        {people.map((person) => (
                                            <option key={person.id} value={person.id}>
                                                {person.name}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                            ))}
                            {errors.folio && (
                                <p role="alert" className="text-sm text-destructive-foreground">
                                    {errors.folio}
                                </p>
                            )}
                            <Button className="w-fit" loading={processing}>
                                Create folio
                            </Button>
                        </>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}
