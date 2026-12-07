import { Form } from '@inertiajs/react';
import { Ban, ChevronDown, Clock, RotateCcw, Undo2 } from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { Fragment, useState } from 'react';

import { RefundPaymentDialog } from '@/components/pms/folio/refund-payment-dialog';
import { AddLineTax, type FolioTaxOption, RemoveLineTax } from '@/components/pms/folio/tax-actions';
import { VoidPaymentDialog } from '@/components/pms/folio/void-payment-dialog';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { cn } from '@/lib/utils';
import type { BadgeData, FolioRow, FolioRowTag, PaymentMethodOption, Tone } from '@/types/pms';

const TAG_ICONS: Record<FolioRowTag, LucideIcon> = {
    scheduled: Clock,
    reversed: Ban,
    reversal: Undo2,
    refund: RotateCcw,
};

const TAG_TONES: Record<Tone, string> = {
    neutral: 'text-muted-foreground',
    info: 'text-info',
    success: 'text-success',
    warning: 'text-warning',
    danger: 'text-destructive',
};

const ROW_TINTS: Partial<Record<Tone, string>> = {
    info: 'bg-info/5 hover:bg-info/10',
    success: 'bg-success/5 hover:bg-success/10',
    warning: 'bg-warning/5 hover:bg-warning/10',
    danger: 'bg-destructive/5 hover:bg-destructive/10',
};

function rowTint(row: FolioRow): string | undefined {
    const tag = row.tags.find((one) => ROW_TINTS[one.tone] !== undefined);
    return tag ? ROW_TINTS[tag.tone] : undefined;
}

function RowTag({ tag, row }: { tag: BadgeData; row: FolioRow }) {
    const Icon = TAG_ICONS[tag.value as FolioRowTag];
    if (!Icon || (tag.value === 'scheduled' && row.level > 0)) {
        return null;
    }

    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <span
                        role="img"
                        aria-label={tag.label}
                        tabIndex={0}
                        className={cn('inline-flex shrink-0 items-center', TAG_TONES[tag.tone])}
                    />
                }
            >
                <Icon className="size-4" />
            </TooltipTrigger>
            <TooltipContent>{tag.label}</TooltipContent>
        </Tooltip>
    );
}

type TableProps = {
    rows: FolioRow[];
    currency: string;
    canRefundOtherMethod: boolean;
    refundMethods: PaymentMethodOption[];
    taxes: FolioTaxOption[];
};

export function FolioRowsTable({ rows, currency, canRefundOtherMethod, refundMethods, taxes }: TableProps) {
    const [scheduledOpen, setScheduledOpen] = useState(true);
    const postedRows = rows.filter((row) => row.state === 'posted');
    const scheduledRows = rows.filter((row) => row.state === 'scheduled');
    const showActions = rows.some(
        (row) => row.canReverse || row.canRefund || row.canVoidPayment || row.addTaxUrl || row.removeTaxUrl,
    );
    const colSpan = showActions ? 4 : 3;

    return (
        <TooltipProvider>
            <div className="overflow-hidden rounded-xl border">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>Date</TableHead>
                            <TableHead>Description</TableHead>
                            <TableHead className="text-right">Amount ({currency})</TableHead>
                            {showActions && (
                                <TableHead className="w-36 text-right">
                                    <span className="sr-only">Actions</span>
                                </TableHead>
                            )}
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {postedRows.length > 0 && (
                            <TableRow className="bg-muted/40 hover:bg-muted/40">
                                <TableCell
                                    colSpan={colSpan}
                                    className="py-1.5 text-xs font-semibold uppercase tracking-wide text-muted-foreground"
                                >
                                    Posted
                                </TableCell>
                            </TableRow>
                        )}
                        {postedRows.map((row) => (
                            <FolioRowLine
                                key={row.id}
                                row={row}
                                currency={currency}
                                showActions={showActions}
                                canRefundOtherMethod={canRefundOtherMethod}
                                refundMethods={refundMethods}
                                taxes={taxes}
                            />
                        ))}
                        {scheduledRows.length > 0 && (
                            <Fragment>
                                <TableRow className="bg-muted/40 hover:bg-muted/40">
                                    <TableCell colSpan={colSpan} className="py-1.5">
                                        <button
                                            type="button"
                                            aria-expanded={scheduledOpen}
                                            onClick={() => setScheduledOpen((open) => !open)}
                                            className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground"
                                        >
                                            <ChevronDown
                                                className={cn(
                                                    'size-3.5 transition-transform',
                                                    !scheduledOpen && '-rotate-90',
                                                )}
                                            />
                                            <span>Scheduled</span>
                                            {!scheduledOpen && (
                                                <span className="font-normal normal-case">
                                                    ({scheduledRows.length} rows hidden)
                                                </span>
                                            )}
                                        </button>
                                    </TableCell>
                                </TableRow>
                                {scheduledOpen &&
                                    scheduledRows.map((row) => (
                                        <FolioRowLine
                                            key={row.id}
                                            row={row}
                                            currency={currency}
                                            showActions={showActions}
                                            canRefundOtherMethod={canRefundOtherMethod}
                                            refundMethods={refundMethods}
                                            taxes={taxes}
                                        />
                                    ))}
                            </Fragment>
                        )}
                        {rows.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={colSpan} className="py-8 text-center text-sm text-muted-foreground">
                                    No posted or scheduled folio rows yet.
                                </TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                </Table>
            </div>
        </TooltipProvider>
    );
}

type RowProps = {
    row: FolioRow;
    currency: string;
    showActions: boolean;
    canRefundOtherMethod: boolean;
    refundMethods: PaymentMethodOption[];
    taxes: FolioTaxOption[];
};

function FolioRowLine({ row, currency, showActions, canRefundOtherMethod, refundMethods, taxes }: RowProps) {
    const isMuted = row.state === 'scheduled' || row.tags.some((t) => t.value === 'reversed' || t.value === 'reversal');
    const isStruck = row.tags.some((t) => t.value === 'reversed');

    return (
        <TableRow className={cn(rowTint(row), isMuted && 'text-muted-foreground', isStruck && 'line-through')}>
            <TableCell className="align-top tabular-nums">
                <div>{row.serviceDate}</div>
                {row.postingDate && <div className="text-xs text-muted-foreground">posted {row.postingDate}</div>}
            </TableCell>
            <TableCell className="align-top">
                <div className={cn('flex items-center gap-2', row.level === 1 && 'ps-6', row.level > 1 && 'ps-12')}>
                    {row.tags.map((tag) => (
                        <RowTag key={tag.value} tag={tag} row={row} />
                    ))}
                    <span className="truncate">{row.description}</span>
                </div>
                {row.note && (
                    <div className={cn('text-xs text-muted-foreground', row.level > 0 && 'ps-6')}>{row.note}</div>
                )}
            </TableCell>
            <TableCell className="text-right align-top tabular-nums">{row.amount}</TableCell>
            {showActions && (
                <TableCell className="text-right align-top">
                    <div className="flex items-center justify-end gap-1">
                        {row.canReverse && row.reverseUrl && (
                            <Form action={row.reverseUrl} method="post">
                                {({ processing }) => (
                                    <Button type="submit" size="sm" variant="ghost" loading={processing}>
                                        {row.removesDiscount ? 'Remove discount' : 'Reverse'}
                                    </Button>
                                )}
                            </Form>
                        )}
                        {row.addTaxUrl && <AddLineTax url={row.addTaxUrl} taxes={taxes} />}
                        {row.removeTaxUrl && <RemoveLineTax url={row.removeTaxUrl} />}
                        {row.canRefund && row.refundUrl && row.refundableAmount && (
                            <RefundPaymentDialog
                                actionUrl={row.refundUrl}
                                currency={currency}
                                defaultAmount={row.refundableAmount}
                                paymentMethod={row.paymentMethod}
                                canRefundOtherMethod={canRefundOtherMethod}
                                refundMethods={refundMethods}
                            />
                        )}
                        {row.canVoidPayment && row.voidPaymentUrl && (
                            <VoidPaymentDialog actionUrl={row.voidPaymentUrl} />
                        )}
                    </div>
                </TableCell>
            )}
        </TableRow>
    );
}
