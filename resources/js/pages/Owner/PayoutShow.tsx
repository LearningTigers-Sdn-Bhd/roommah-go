import { Head, Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';

import type { OwnerPayoutItem } from '@/components/pms/statements/types';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { OwnerLayout } from '@/layouts/owner-layout';

type Props = {
    payout: OwnerPayoutItem;
    currency: string;
    baseUrl: string;
};

export default function OwnerPayoutShow({ payout, currency, baseUrl }: Props) {
    return (
        <OwnerLayout
            title={`Payout ${payout.number}`}
            actions={
                <>
                    <a href="?format=pdf" className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        Download voucher
                    </a>
                    <Link href={`${baseUrl}/payouts`} className={buttonVariants({ size: 'sm', variant: 'outline' })}>
                        <ArrowLeft className="size-3.5" aria-hidden="true" />
                        Back to payouts
                    </Link>
                </>
            }
        >
            <Head title={`Payout ${payout.number}`} />

            <Card>
                <CardHeader>
                    <CardTitle className="tabular-nums">
                        {currency} {payout.amount}
                    </CardTitle>
                    <CardDescription>
                        {payout.monthLabel} · Statement {payout.statementNumber}
                    </CardDescription>
                </CardHeader>
                <CardContent className="grid gap-4 sm:grid-cols-2">
                    <div>
                        <p className="text-xs text-muted-foreground">Paid on</p>
                        <p className="text-sm font-medium tabular-nums">{payout.paidOn}</p>
                    </div>
                    <div>
                        <p className="text-xs text-muted-foreground">Method</p>
                        <p className="text-sm font-medium">{payout.methodLabel}</p>
                    </div>
                    {payout.reference && (
                        <div>
                            <p className="text-xs text-muted-foreground">Reference</p>
                            <p className="text-sm font-medium">{payout.reference}</p>
                        </div>
                    )}
                    {payout.bankSnapshot && (
                        <div>
                            <p className="text-xs text-muted-foreground">Bank account</p>
                            <p className="text-sm font-medium">
                                {payout.bankSnapshot.bankName} · {payout.bankSnapshot.accountNumberMasked}
                            </p>
                        </div>
                    )}
                    {payout.notes && (
                        <div className="sm:col-span-2">
                            <p className="text-xs text-muted-foreground">Notes</p>
                            <p className="text-sm">{payout.notes}</p>
                        </div>
                    )}
                </CardContent>
            </Card>
        </OwnerLayout>
    );
}
