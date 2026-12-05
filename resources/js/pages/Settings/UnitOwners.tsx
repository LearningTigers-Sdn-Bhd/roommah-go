import { Form, Head, Link } from '@inertiajs/react';
import { Landmark, Plus, Settings2, Users } from 'lucide-react';
import { useState } from 'react';

import { BankAccountDialog } from '@/components/pms/owners/bank-account-dialog';
import { OwnerFormDialog } from '@/components/pms/owners/owner-form-dialog';
import { OwnershipPeriodDialog } from '@/components/pms/owners/ownership-period-dialog';
import type { UnitOwnerRow, UnitOwnersDirectoryData } from '@/components/pms/owners/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = {
    directory: UnitOwnersDirectoryData;
    kindOptions: EnumOption[];
    canManage: boolean;
    canRevealBank: boolean;
    baseUrl: string;
};

export default function UnitOwners({ directory, kindOptions, canManage, canRevealBank, baseUrl }: Props) {
    const [ownerModal, setOwnerModal] = useState<{ open: boolean; owner: UnitOwnerRow | null }>({
        open: false,
        owner: null,
    });
    const [periodOpen, setPeriodOpen] = useState(false);
    const [bankOwner, setBankOwner] = useState<UnitOwnerRow | null>(null);
    const propBase = baseUrl.replace('/settings/unit-owners', '');

    return (
        <AppLayout
            title="Unit owners"
            actions={
                <div className="flex items-center gap-2">
                    <Link
                        href={`${baseUrl}/configuration`}
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        <Settings2 className="size-3.5" aria-hidden="true" />
                        Configuration
                    </Link>
                    {canManage && directory.owners.length > 0 && directory.units.length > 0 && (
                        <Button size="sm" variant="outline" onClick={() => setPeriodOpen(true)}>
                            <Users className="size-3.5" aria-hidden="true" />
                            Assign unit
                        </Button>
                    )}
                    {canManage && (
                        <Button size="sm" onClick={() => setOwnerModal({ open: true, owner: null })}>
                            <Plus className="size-3.5" aria-hidden="true" />
                            Add unit owner
                        </Button>
                    )}
                </div>
            }
        >
            <Head title="Unit owners" />

            <Card>
                <CardHeader>
                    <CardTitle>Owners directory</CardTitle>
                    <CardDescription>
                        People and companies who own units at this property. Bank numbers stay masked unless revealed.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {directory.owners.length === 0 ? (
                        <p className="py-6 text-sm text-muted-foreground">
                            No unit owners yet. Add the people who own the units you manage.
                        </p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Unit owners table" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Owner</TableHead>
                                        <TableHead>Portal login</TableHead>
                                        <TableHead>Bank account</TableHead>
                                        <TableHead className="text-right">Active units</TableHead>
                                        <TableHead className="text-right">Actions</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {directory.owners.map((owner) => (
                                        <TableRow key={owner.id}>
                                            <TableCell>
                                                <div className="flex items-center gap-2">
                                                    <span className="font-medium">{owner.name}</span>
                                                    <Badge variant="outline">{owner.kindLabel}</Badge>
                                                </div>
                                                {owner.email && (
                                                    <p className="text-xs text-muted-foreground">{owner.email}</p>
                                                )}
                                            </TableCell>
                                            <TableCell>
                                                {owner.loginEmail ? (
                                                    <div className="flex flex-col gap-1">
                                                        <span className="text-sm">{owner.loginEmail}</span>
                                                        {owner.loginStatus && <StatusBadge badge={owner.loginStatus} />}
                                                    </div>
                                                ) : (
                                                    <span className="text-sm text-muted-foreground">None</span>
                                                )}
                                            </TableCell>
                                            <TableCell className="tabular-nums">
                                                {owner.bank ? (
                                                    <div className="text-sm">
                                                        <span>{owner.bank.bankName}</span>
                                                        <p className="font-mono text-xs text-muted-foreground">
                                                            {owner.bank.accountNumber}
                                                        </p>
                                                    </div>
                                                ) : (
                                                    <span className="text-sm text-muted-foreground">Not set</span>
                                                )}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">{owner.unitCount}</TableCell>
                                            <TableCell className="text-right">
                                                <div className="flex justify-end gap-1.5">
                                                    <Button
                                                        size="sm"
                                                        variant="outline"
                                                        onClick={() => setBankOwner(owner)}
                                                    >
                                                        <Landmark className="size-3.5" aria-hidden="true" />
                                                        Bank
                                                    </Button>
                                                    {canManage && (
                                                        <>
                                                            <Button
                                                                size="sm"
                                                                variant="ghost"
                                                                onClick={() => setOwnerModal({ open: true, owner })}
                                                            >
                                                                Edit
                                                            </Button>
                                                            <Form action={`${baseUrl}/${owner.id}`} method="delete">
                                                                {({ processing }) => (
                                                                    <Button
                                                                        type="submit"
                                                                        size="sm"
                                                                        variant="ghost"
                                                                        loading={processing}
                                                                    >
                                                                        Archive
                                                                    </Button>
                                                                )}
                                                            </Form>
                                                        </>
                                                    )}
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Unit ownership shares</CardTitle>
                    <CardDescription>
                        Every assigned unit period must total 100.00% across its owners. End a period before handing
                        over a unit.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {directory.periods.length === 0 ? (
                        <p className="py-4 text-sm text-muted-foreground">No units assigned to owners yet.</p>
                    ) : (
                        <div tabIndex={0} role="region" aria-label="Unit ownership periods" className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Unit</TableHead>
                                        <TableHead>Dates</TableHead>
                                        <TableHead>Management fee</TableHead>
                                        <TableHead>Owners & shares</TableHead>
                                        <TableHead className="text-right">Action</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {directory.periods.map((p) => (
                                        <TableRow key={p.id}>
                                            <TableCell className="font-medium">
                                                {p.unitName} ·{' '}
                                                <span className="text-muted-foreground">{p.unitTypeName}</span>
                                            </TableCell>
                                            <TableCell className="tabular-nums text-sm">
                                                {p.startsOn} → {p.endsOn ?? 'Present'}
                                            </TableCell>
                                            <TableCell className="tabular-nums">{p.managementFeePercent}%</TableCell>
                                            <TableCell className="text-sm">
                                                {p.shares.map((s) => `${s.ownerName} (${s.sharePercent}%)`).join(', ')}
                                            </TableCell>
                                            <TableCell className="text-right">
                                                {canManage && !p.endsOn && (
                                                    <Form
                                                        action={`${propBase}/settings/unit-ownerships/${p.id}/end`}
                                                        method="post"
                                                    >
                                                        {({ processing }) => (
                                                            <>
                                                                <input
                                                                    type="hidden"
                                                                    name="ends_on"
                                                                    value={directory.today}
                                                                />
                                                                <Button
                                                                    type="submit"
                                                                    size="sm"
                                                                    variant="outline"
                                                                    loading={processing}
                                                                >
                                                                    End today
                                                                </Button>
                                                            </>
                                                        )}
                                                    </Form>
                                                )}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </CardContent>
            </Card>

            {ownerModal.open && (
                <OwnerFormDialog
                    open={ownerModal.open}
                    onOpenChange={(open) => setOwnerModal({ open, owner: open ? ownerModal.owner : null })}
                    actionUrl={ownerModal.owner ? `${baseUrl}/${ownerModal.owner.id}` : baseUrl}
                    method={ownerModal.owner ? 'put' : 'post'}
                    owner={ownerModal.owner}
                    kindOptions={kindOptions}
                />
            )}

            {periodOpen && (
                <OwnershipPeriodDialog
                    open={periodOpen}
                    onOpenChange={setPeriodOpen}
                    actionUrl={`${propBase}/settings/unit-ownerships`}
                    units={directory.units}
                    owners={directory.owners}
                    defaultFee={directory.defaultManagementFeePercent}
                    today={directory.today}
                />
            )}

            {bankOwner && (
                <BankAccountDialog
                    open={true}
                    onOpenChange={(open) => !open && setBankOwner(null)}
                    owner={bankOwner}
                    updateUrl={`${baseUrl}/${bankOwner.id}/bank`}
                    revealUrl={`${baseUrl}/${bankOwner.id}/bank/reveal`}
                    canManage={canManage && canRevealBank}
                    canReveal={canRevealBank}
                />
            )}
        </AppLayout>
    );
}
