import { Form, Head, Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import type { CompanyDetail, CompanyUrls } from '@/components/pms/city-ledger/types';
import { Badge } from '@/components/ui/badge';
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
    tab: 'details' | 'credit' | 'rates' | 'portal' | 'payments' | 'statement';
    company: CompanyDetail;
    canManage: boolean;
    urls: CompanyUrls;
    moreActions?: ReactNode;
    children: ReactNode;
};

export function CompanyLayout({ tab, company, canManage, urls, moreActions, children }: Props) {
    const [confirmOpen, setConfirmOpen] = useState(false);
    const isActive = company.status.value === 'active';

    return (
        <AppLayout
            title={company.name}
            actions={
                <>
                    <StatusBadge badge={company.status} />
                    {company.credit.overLimit && <Badge variant="error">Over limit</Badge>}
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
                    {moreActions}
                </>
            }
        >
            <Head title={company.name} />
            <nav aria-label="Company sections" className="flex flex-wrap items-center gap-1 border-b pb-2">
                {(
                    [
                        ['details', 'Details'],
                        ['credit', 'Credit'],
                        ['rates', 'Rates'],
                        ['portal', 'Portal'],
                        ['payments', 'Payments'],
                        ['statement', 'Statement'],
                    ] as const
                ).map(([section, label]) => (
                    <Link
                        key={section}
                        href={urls[section]}
                        aria-current={tab === section ? 'page' : undefined}
                        className={buttonVariants({ variant: tab === section ? 'secondary' : 'ghost', size: 'sm' })}
                    >
                        {label}
                    </Link>
                ))}
            </nav>
            {children}
        </AppLayout>
    );
}
