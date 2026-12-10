import { Form, Link } from '@inertiajs/react';

import { FinanceFormErrors } from '@/components/pms/commissions/commission-fields';
import { Button, buttonVariants } from '@/components/ui/button';
import { type EInvoiceDocument, einvoiceStatuses } from './einvoice-labels';

export type FolioEInvoiceProps =
    | { document: EInvoiceDocument; href: string }
    | {
          ready: boolean;
          settingsUrl: string;
          guestUrl: string;
          buyerLabel?: string;
          action: string;
          requestKey: string;
      };

export function FolioEInvoice(props: FolioEInvoiceProps) {
    if ('document' in props) {
        const { document, href } = props;
        const label =
            document.kind === 'monthly' ? 'In monthly summary' : `E-invoice · ${einvoiceStatuses[document.status]}`;
        return (
            <Link className={buttonVariants({ variant: 'outline' })} href={href}>
                {label}
            </Link>
        );
    }

    return (
        <Form action={props.action} method="post" className="grid gap-1.5">
            {({ processing, errors }) => (
                <>
                    <input type="hidden" name="idempotency_key" value={props.requestKey} />
                    <div className="flex flex-wrap items-center gap-2">
                        <Button type="submit" variant="outline" disabled={processing || !props.ready}>
                            Issue e-invoice
                        </Button>
                        <Link className="text-sm underline" href={props.ready ? props.guestUrl : props.settingsUrl}>
                            {props.ready ? (props.buyerLabel ?? 'Guest tax details') : 'Complete e-invoice setup'}
                        </Link>
                    </div>
                    <FinanceFormErrors errors={errors} />
                </>
            )}
        </Form>
    );
}
