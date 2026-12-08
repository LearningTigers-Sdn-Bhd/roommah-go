import { Form } from '@inertiajs/react';

import { CompanyLayout } from '@/components/pms/city-ledger/company-layout';
import { InvoicePagination } from '@/components/pms/city-ledger/invoice-pagination';
import type { CompanyDetail, CompanyUrls } from '@/components/pms/city-ledger/types';
import { type ReportSection, ReportTable } from '@/components/pms/reports/report-table';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

type Props = {
    company: CompanyDetail;
    statement: {
        from: string;
        to: string;
        openingBalance: string;
        closingBalance: string;
        sections: ReportSection[];
    };
    page: number;
    pages: number;
    businessDate: string;
    currency: string;
    canManage: boolean;
    urls: CompanyUrls;
};

export default function Statement({ company, statement, page, pages, businessDate, currency, canManage, urls }: Props) {
    const { from, to, openingBalance, sections } = statement;
    const query = new URLSearchParams({ from, to });

    return (
        <CompanyLayout tab="statement" company={company} canManage={canManage} urls={urls}>
            <div className="flex flex-wrap items-end justify-between gap-3">
                <Form
                    action={urls.statement}
                    method="get"
                    key={query.toString()}
                    className="flex flex-wrap items-end gap-3"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-1.5">
                                <Label htmlFor="statement-from">From</Label>
                                <Input
                                    id="statement-from"
                                    name="from"
                                    type="date"
                                    defaultValue={from}
                                    max={businessDate}
                                    required
                                />
                            </div>
                            <div className="grid gap-1.5">
                                <Label htmlFor="statement-to">To</Label>
                                <Input
                                    id="statement-to"
                                    name="to"
                                    type="date"
                                    defaultValue={to}
                                    max={businessDate}
                                    required
                                />
                            </div>
                            <Button type="submit" variant="outline" loading={processing}>
                                Apply
                            </Button>
                            {errors.from && (
                                <p role="alert" className="text-sm text-destructive-foreground">
                                    {errors.from}
                                </p>
                            )}
                        </>
                    )}
                </Form>
                <a className={buttonVariants({ variant: 'outline' })} href={`${urls.statement}.pdf?${query}`}>
                    Download PDF
                </a>
            </div>
            <Card>
                <CardContent className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                    <span className="text-sm text-muted-foreground">Opening balance</span>
                    <span className="font-medium tabular-nums">
                        {currency} {openingBalance}
                    </span>
                </CardContent>
            </Card>
            {sections.map((section) => (
                <ReportTable key={section.title} section={section} />
            ))}
            <InvoicePagination
                page={page}
                more={page < pages}
                href={(next) => `${urls.statement}?${query}&page=${next}`}
            />
        </CompanyLayout>
    );
}
