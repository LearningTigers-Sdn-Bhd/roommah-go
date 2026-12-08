import { Form, Head, Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { useState } from 'react';

import { CompanyCreditTab } from '@/components/pms/city-ledger/company-credit-tab';
import { CompanyDetailsTab } from '@/components/pms/city-ledger/company-details-tab';
import { CompanyRatesTab, type CompanyRate } from '@/components/pms/city-ledger/company-rates-tab';
import type { AgentPaymentDefaults, CompanyDetail, CompanyUrls, EnumOption } from '@/components/pms/city-ledger/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    tab: 'details' | 'credit' | 'rates';
    company: CompanyDetail;
    types?: EnumOption[];
    markets?: EnumOption[];
    countries?: EnumOption[];
    rates?: CompanyRate[];
    agentPaymentDefaults?: AgentPaymentDefaults | null;
    canManage: boolean;
    currency: string;
    urls: CompanyUrls;
};

export default function CompanyShow({
    tab,
    company,
    types = [],
    markets = [],
    countries = [],
    rates = [],
    agentPaymentDefaults = null,
    canManage,
    currency,
    urls,
}: Props) {
    const [confirmOpen, setConfirmOpen] = useState(false);
    const isActive = company.status.value === 'active';

    return (
        <AppLayout
            title={company.name}
            actions={
                <>
                    <StatusBadge badge={company.status} />
                    <Link href={urls.index} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                        <ArrowLeft className="size-4" aria-hidden="true" />
                        Companies
                    </Link>
                    {canManage && isActive && (
                        <Dialog open={confirmOpen} onOpenChange={setConfirmOpen}>
                            <DialogTrigger render={<Button variant="destructive-outline" size="sm" />}>
                                Suspend
                            </DialogTrigger>
                            <DialogPopup>
                                <DialogHeader>
                                    <DialogTitle>Suspend {company.name}?</DialogTitle>
                                    <DialogDescription>
                                        Suspended companies cannot be selected on new bookings. Existing stays and
                                        records are kept.
                                    </DialogDescription>
                                </DialogHeader>
                                <DialogFooter>
                                    <DialogClose render={<Button variant="outline" type="button" />}>
                                        Cancel
                                    </DialogClose>
                                    <Form action={urls.suspend} method="post" onSuccess={() => setConfirmOpen(false)}>
                                        {({ processing }) => (
                                            <Button type="submit" variant="destructive" loading={processing}>
                                                Suspend company
                                            </Button>
                                        )}
                                    </Form>
                                </DialogFooter>
                            </DialogPopup>
                        </Dialog>
                    )}
                    {canManage && !isActive && (
                        <Form action={urls.reactivate} method="post">
                            {({ processing }) => (
                                <Button type="submit" variant="outline" size="sm" loading={processing}>
                                    Reactivate
                                </Button>
                            )}
                        </Form>
                    )}
                </>
            }
        >
            <Head title={company.name} />
            <nav aria-label="Company sections" className="flex items-center gap-1 border-b pb-2">
                <Link
                    href={urls.details}
                    aria-current={tab === 'details' ? 'page' : undefined}
                    className={buttonVariants({ variant: tab === 'details' ? 'secondary' : 'ghost', size: 'sm' })}
                >
                    Details
                </Link>
                <Link
                    href={urls.credit}
                    aria-current={tab === 'credit' ? 'page' : undefined}
                    className={buttonVariants({ variant: tab === 'credit' ? 'secondary' : 'ghost', size: 'sm' })}
                >
                    Credit
                </Link>
                <Link
                    href={urls.rates}
                    aria-current={tab === 'rates' ? 'page' : undefined}
                    className={buttonVariants({ variant: tab === 'rates' ? 'secondary' : 'ghost', size: 'sm' })}
                >
                    Rates
                </Link>
            </nav>
            {tab === 'details' && (
                <CompanyDetailsTab
                    company={company}
                    types={types}
                    markets={markets}
                    countries={countries}
                    canManage={canManage}
                    urls={urls}
                />
            )}
            {tab === 'credit' && (
                <CompanyCreditTab
                    company={company}
                    agentPaymentDefaults={agentPaymentDefaults}
                    canManage={canManage}
                    currency={currency}
                    urls={urls}
                />
            )}
            {tab === 'rates' && <CompanyRatesTab market={company.marketLabel} rates={rates} />}
        </AppLayout>
    );
}
