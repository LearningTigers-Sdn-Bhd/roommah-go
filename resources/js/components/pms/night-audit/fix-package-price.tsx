import { router } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { jsonRequest } from '@/lib/json-request';

type Night = { nightId: number; date: string; oldAmount: string; newAmount: string; charged: boolean };
type Preview = {
    title: string;
    total: string;
    wholeStay: boolean;
    blockedReason?: string;
    nights: Night[];
    chargedNights: Night[];
};

export function FixPackagePrice({ previewUrl, url, currency }: { previewUrl: string; url: string; currency: string }) {
    const [open, setOpen] = useState(false);
    const [loading, setLoading] = useState(false);
    const [preview, setPreview] = useState<Preview>();
    const [error, setError] = useState('');

    async function request(apply: boolean) {
        setLoading(true);
        setError('');
        try {
            if (apply) {
                await jsonRequest(url, 'POST', {});
                setOpen(false);
                router.reload({ only: ['audits', 'readiness'] });
            } else {
                setPreview(await jsonRequest<Preview>(previewUrl, 'POST', {}));
            }
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Could not fix the package price.');
        } finally {
            setLoading(false);
        }
    }

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger
                render={<Button size="sm" variant="outline" />}
                onClick={() => {
                    setPreview(undefined);
                    void request(false);
                }}
            >
                Fix package price
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>{preview?.title ?? 'Fix package price'}</DialogTitle>
                </DialogHeader>
                <DialogPanel className="grid gap-3">
                    {loading && !preview && <p role="status">Loading package nights…</p>}
                    {preview && (
                        <>
                            <p className="tabular-nums">
                                Package total {currency} {preview.total}
                            </p>
                            {preview.wholeStay && (
                                <p className="text-sm">
                                    Changed posted nights are reversed and posted again at their new amounts.
                                </p>
                            )}
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Night</TableHead>
                                        <TableHead>Current ({currency})</TableHead>
                                        <TableHead>New ({currency})</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {[...preview.nights, ...(preview.chargedNights ?? [])].map((night) => (
                                        <TableRow key={night.nightId} className="tabular-nums">
                                            <TableCell>
                                                {night.date}
                                                {night.charged &&
                                                    (night.oldAmount === night.newAmount
                                                        ? ' · Posted'
                                                        : ' · Corrected on apply')}
                                            </TableCell>
                                            <TableCell>{night.oldAmount}</TableCell>
                                            <TableCell>{night.newAmount}</TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </>
                    )}
                    {(error || preview?.blockedReason) && (
                        <p role="alert" className="text-sm text-destructive-foreground">
                            {error || preview?.blockedReason}
                        </p>
                    )}
                </DialogPanel>
                <DialogFooter>
                    <Button
                        disabled={!preview || Boolean(preview.blockedReason) || loading}
                        loading={loading}
                        onClick={() => void request(true)}
                    >
                        Apply prices
                    </Button>
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}
