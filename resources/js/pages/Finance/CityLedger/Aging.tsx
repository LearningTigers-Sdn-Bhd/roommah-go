import { Form, Head } from '@inertiajs/react';

import { InvoicePagination } from '@/components/pms/city-ledger/invoice-pagination';
import { type ReportSection, ReportTable } from '@/components/pms/reports/report-table';
import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    section: ReportSection;
    asAt: string;
    businessDate: string;
    url: string;
    page: number;
    pages: number;
};

export default function Aging({ section, asAt, businessDate, url, page, pages }: Props) {
    const query = new URLSearchParams({ as_at: asAt });
    const downloadButton = buttonVariants({ variant: 'outline', size: 'sm' });

    return (
        <AppLayout
            title="AR aging"
            actions={
                <>
                    <a href={`${url}.csv?${query}`} className={downloadButton}>
                        Download CSV
                    </a>
                    <a href={`${url}.pdf?${query}`} className={downloadButton}>
                        Download PDF
                    </a>
                </>
            }
        >
            <Head title="AR aging" />
            <Form action={url} method="get" key={asAt} className="flex flex-wrap items-end gap-3">
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-1.5">
                            <Label htmlFor="as-at">As at</Label>
                            <Input
                                id="as-at"
                                name="as_at"
                                type="date"
                                defaultValue={asAt}
                                max={businessDate}
                                required
                            />
                        </div>
                        <Button type="submit" variant="outline" loading={processing}>
                            Apply
                        </Button>
                        {errors.as_at && (
                            <p role="alert" className="text-sm text-destructive-foreground">
                                {errors.as_at}
                            </p>
                        )}
                    </>
                )}
            </Form>
            <ReportTable section={section} />
            <InvoicePagination page={page} more={page < pages} href={(next) => `${url}?${query}&page=${next}`} />
        </AppLayout>
    );
}
