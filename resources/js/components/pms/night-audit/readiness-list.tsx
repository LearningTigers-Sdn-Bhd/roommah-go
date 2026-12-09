import { Link, router } from '@inertiajs/react';
import { AlertTriangle } from 'lucide-react';
import { useState } from 'react';

import { FixPackagePrice } from '@/components/pms/night-audit/fix-package-price';
import { Button, buttonVariants } from '@/components/ui/button';
import {
    Dialog,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';

import { jsonRequest } from '@/lib/json-request';

export type ReadinessItem = {
    check: string;
    label: string;
    stayRef: string;
    guestName: string;
    detail: string;
    advice: string;
    stayUrl: string;
    folioUrl: string;
    fixKind?: 'assign' | 'no-show' | 'extend';
    fixUrl?: string;
    noShowFee?: string;
    retryUrl?: string;
    dismissUrl?: string;
    fixPriceUrl?: string;
    fixPricePreviewUrl?: string;
};

const fixLabels = { assign: 'Assign a unit or bed', 'no-show': 'Mark no-show', extend: 'Extend 1 night' };

function ReadinessRow({ item, currency }: { item: ReadinessItem; currency: string }) {
    const [processing, setProcessing] = useState(false);
    const [error, setError] = useState('');
    const [reason, setReason] = useState('');
    const [open, setOpen] = useState(false);
    const fix = item.fixKind;
    const fixLabel = fix && fixLabels[fix];
    const isDismiss = Boolean(item.dismissUrl);
    const button = buttonVariants({ size: 'sm', variant: 'outline' });

    async function submit(url: string, data: unknown) {
        setProcessing(true);
        setError('');
        try {
            await jsonRequest(url, 'POST', data);
            setOpen(false);
            router.reload({ only: ['readiness', 'audits'] });
        } catch (e) {
            setError(e instanceof Error ? e.message : 'The action could not be completed.');
        } finally {
            setProcessing(false);
        }
    }

    return (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm">
            <div className="flex flex-col gap-0.5">
                <div className="font-medium">
                    {[item.label, item.stayRef, item.guestName].filter(Boolean).join(' · ')}
                </div>
                <div className="text-xs text-muted-foreground">
                    {item.detail} {item.advice}
                </div>
                {!open && error && (
                    <p role="alert" className="text-destructive">
                        {error}
                    </p>
                )}
            </div>
            <div className="flex flex-wrap items-center gap-2">
                {item.stayUrl && (
                    <Link href={item.stayUrl} className={button}>
                        Open
                    </Link>
                )}
                {item.folioUrl && (item.check.includes('folio') || item.check === 'money_held_on_closed_booking') && (
                    <Link href={item.folioUrl} className={button}>
                        Open folio
                    </Link>
                )}
                {item.retryUrl && (
                    <Button
                        size="sm"
                        variant="outline"
                        loading={processing}
                        onClick={() => void submit(item.retryUrl!, {})}
                    >
                        Retry
                    </Button>
                )}
                {item.fixPriceUrl && item.fixPricePreviewUrl && (
                    <FixPackagePrice url={item.fixPriceUrl} previewUrl={item.fixPricePreviewUrl} currency={currency} />
                )}
                {fix === 'assign' && item.fixUrl && (
                    <Button
                        size="sm"
                        variant="outline"
                        loading={processing}
                        onClick={() => void submit(item.fixUrl!, { fix })}
                    >
                        {fixLabel}
                    </Button>
                )}
                {(isDismiss || (fixLabel && fix !== 'assign')) && (
                    <Dialog
                        open={open}
                        onOpenChange={(next) => {
                            setOpen(next);
                            setError('');
                        }}
                    >
                        <DialogTrigger render={<Button size="sm" variant="outline" />}>
                            {isDismiss ? 'Dismiss' : fixLabel}
                        </DialogTrigger>
                        <DialogPopup>
                            <DialogHeader>
                                <DialogTitle>{isDismiss ? 'Dismiss audit exception' : fixLabel}</DialogTitle>
                            </DialogHeader>
                            <DialogPanel>
                                {isDismiss ? (
                                    <Label className="flex flex-col items-start gap-2">
                                        Reason
                                        <textarea
                                            className="min-h-20 w-full rounded-md border bg-background p-2"
                                            required
                                            maxLength={500}
                                            value={reason}
                                            onChange={(e) => setReason(e.target.value)}
                                        />
                                    </Label>
                                ) : (
                                    <p className="text-sm">
                                        {fix === 'no-show'
                                            ? `No-show fee: ${currency} ${item.noShowFee}.`
                                            : 'Add one night at the stay’s rate and move the departure to tomorrow.'}
                                    </p>
                                )}
                                {error && (
                                    <p role="alert" className="text-sm text-destructive">
                                        {error}
                                    </p>
                                )}
                            </DialogPanel>
                            <DialogFooter>
                                <Button
                                    loading={processing}
                                    disabled={isDismiss && !reason.trim()}
                                    onClick={() => {
                                        const url = item.dismissUrl || item.fixUrl;
                                        if (url)
                                            void submit(url, isDismiss ? { reason } : { fix, fee: item.noShowFee });
                                    }}
                                >
                                    {isDismiss ? 'Dismiss exception' : fixLabel}
                                </Button>
                            </DialogFooter>
                        </DialogPopup>
                    </Dialog>
                )}
            </div>
        </div>
    );
}

export function ReadinessList({ title, items, currency }: { title: string; items: ReadinessItem[]; currency: string }) {
    return (
        <section className="flex flex-col gap-2">
            <h2 className="flex items-center gap-1.5 text-sm font-medium">
                <AlertTriangle className="size-4 text-warning" />
                {title}
            </h2>
            {items.map((item) => (
                <ReadinessRow
                    key={item.dismissUrl ?? `${item.check}-${item.stayUrl}`}
                    item={item}
                    currency={currency}
                />
            ))}
        </section>
    );
}
