import { Head, Link } from '@inertiajs/react';

import {
    RatePlanCompanyAccessForm,
    type RatePlanCompanySettings,
} from '@/components/pms/rates/rate-plan-company-access-form';
import { RatePlanCompanyLinks, type RatePlanCompany } from '@/components/pms/rates/rate-plan-company-links';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Props = RatePlanCompanySettings & {
    planName: string;
    canManageLinks: boolean;
    companies: RatePlanCompany[];
    listUrl: string;
    companyRatesBaseUrl: string;
};

export default function Companies(props: Props) {
    const { planName, archived, companyAccess, companyMarket, companyAtDesk, companyInPortal, listUrl, url } = props;
    return (
        <AppLayout
            title={planName}
            actions={
                <Link href={listUrl} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                    Rate plans
                </Link>
            }
        >
            <Head title={`${planName} · Companies`} />
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>Company access</CardTitle>
                </CardHeader>
                <CardContent>
                    <RatePlanCompanyAccessForm
                        key={JSON.stringify([url, companyAccess, companyMarket, companyAtDesk, companyInPortal])}
                        {...props}
                    />
                </CardContent>
            </Card>
            {companyAccess === 'selected' && (
                <RatePlanCompanyLinks
                    companies={props.companies}
                    url={url}
                    companyRatesBaseUrl={props.companyRatesBaseUrl}
                    archived={archived}
                    canManageLinks={props.canManageLinks}
                />
            )}
        </AppLayout>
    );
}
