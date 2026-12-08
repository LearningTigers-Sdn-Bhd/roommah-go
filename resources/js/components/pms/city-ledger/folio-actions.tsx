import { Link } from '@inertiajs/react';

import { ConfirmArAction } from '@/components/pms/city-ledger/confirm-action';
import { buttonVariants } from '@/components/ui/button';

export type CityLedgerFolio = {
    invoice_id: number | null;
    invoice_number: string | null;
    can_settle: boolean;
    einvoice_locked: boolean;
    credit_notes: string[];
    has_allocations: boolean;
    warning: string;
};

type Props = {
    folio: { id: number; status: string; payer: string; balance: string };
    cityLedger: CityLedgerFolio;
    propertyCode: string;
    currency: string;
    canInvoice: boolean;
    canViewInvoice: boolean;
    canClose: boolean;
    canReopen: boolean;
};

export function CityLedgerFolioActions({
    folio,
    cityLedger,
    propertyCode,
    currency,
    canInvoice,
    canViewInvoice,
    canClose,
    canReopen,
}: Props) {
    const folioUrl = `/p/${propertyCode}/folios/${folio.id}`;
    const invoiceUrl = `/p/${propertyCode}/finance/city-ledger/invoices/${cityLedger.invoice_id}`;
    const hasCredits = cityLedger.credit_notes.length > 0;
    return (
        <div className="flex flex-wrap items-center gap-2">
            {canInvoice && cityLedger.can_settle && (
                <ConfirmArAction
                    url={`${folioUrl}/city-ledger`}
                    title="Settle to City ledger"
                    description={`Issue an invoice to ${folio.payer} for ${currency} ${folio.balance}.`}
                >
                    {cityLedger.warning && <p role="status">{cityLedger.warning}</p>}
                </ConfirmArAction>
            )}
            {cityLedger.invoice_id && canViewInvoice && (
                <Link href={invoiceUrl} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                    Invoice {cityLedger.invoice_number}
                </Link>
            )}
            {cityLedger.invoice_id && canInvoice && (
                <ConfirmArAction
                    url={`${folioUrl}/void-invoice`}
                    title="Void invoice and reopen"
                    description={
                        cityLedger.einvoice_locked
                            ? 'An active MyInvois submission holds this folio. Issue a credit note to correct the invoice.'
                            : 'Void the AR invoice and return its balance to this folio.'
                    }
                    destructive
                    blocked={cityLedger.einvoice_locked || hasCredits || cityLedger.has_allocations}
                >
                    {hasCredits && <p>Void {cityLedger.credit_notes.join(', ')} on the invoice first.</p>}
                    {cityLedger.has_allocations && <p>Reverse active allocations on the invoice first.</p>}
                </ConfirmArAction>
            )}
            {canClose && folio.status === 'open' && Number(folio.balance) === 0 && (
                <ConfirmArAction
                    url={`${folioUrl}/closure`}
                    title="Close folio"
                    description="Close this folio at zero balance."
                />
            )}
            {canReopen && folio.status === 'closed' && !cityLedger.invoice_id && !cityLedger.einvoice_locked && (
                <ConfirmArAction
                    url={`${folioUrl}/closure`}
                    method="delete"
                    title="Reopen folio"
                    description="Reopen this folio so staff can correct its lines."
                />
            )}
        </div>
    );
}
