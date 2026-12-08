import { Button as BaseButton } from '@base-ui/react/button';
import { Form, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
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
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AddRatePlanCompanies } from './add-rate-plan-companies';

export type RatePlanCompany = {
    id: number;
    name: string;
    atDesk: boolean;
    inPortal: boolean;
    linked: boolean;
};

type LinksProps = {
    companies: RatePlanCompany[];
    url: string;
    companyRatesBaseUrl: string;
    archived: boolean;
    canManageLinks: boolean;
};

export function RatePlanCompanyLinks({ companies, url, companyRatesBaseUrl, archived, canManageLinks }: LinksProps) {
    const linked = companies.filter((company) => company.linked);
    const candidates = companies.filter((company) => !company.linked);
    return (
        <Card>
            <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <CardTitle>Selected companies</CardTitle>
                    {canManageLinks && <AddRatePlanCompanies companies={candidates} url={url} />}
                </div>
            </CardHeader>
            <CardContent>
                {linked.length ? (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Company</TableHead>
                                <TableHead>Front desk</TableHead>
                                <TableHead>Portal</TableHead>
                                {canManageLinks && <TableHead>Actions</TableHead>}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {linked.map((company) => (
                                <CompanyRow
                                    key={company.id}
                                    company={company}
                                    url={`${url}/${company.id}`}
                                    companyRatesBaseUrl={companyRatesBaseUrl}
                                    archived={archived}
                                    canManageLinks={canManageLinks}
                                />
                            ))}
                        </TableBody>
                    </Table>
                ) : (
                    <p className="text-sm text-muted-foreground">No company has this rate yet.</p>
                )}
            </CardContent>
        </Card>
    );
}

function CompanyRow({
    company,
    url,
    companyRatesBaseUrl,
    archived,
    canManageLinks,
}: Omit<LinksProps, 'companies'> & { company: RatePlanCompany }) {
    const form = useForm({ at_desk: company.atDesk, in_portal: company.inPortal });
    const save = (desk: boolean, portal: boolean) => {
        form.clearErrors();
        form.transform(() => ({ at_desk: desk, in_portal: portal }));
        form.put(url, { preserveScroll: true });
    };
    return (
        <TableRow>
            <TableCell>
                {companyRatesBaseUrl ? (
                    <Link href={`${companyRatesBaseUrl}/${company.id}/rates`} className="underline underline-offset-4">
                        {company.name}
                    </Link>
                ) : (
                    company.name
                )}
                {form.errors.at_desk && (
                    <p role="alert" className="text-sm text-destructive-foreground">
                        {form.errors.at_desk}
                    </p>
                )}
            </TableCell>
            <TableCell>
                <input
                    type="checkbox"
                    aria-label={`Front desk for ${company.name}`}
                    checked={company.atDesk}
                    disabled={archived || form.processing}
                    onChange={(event) => save(event.target.checked, company.inPortal)}
                />
            </TableCell>
            <TableCell>
                <input
                    type="checkbox"
                    aria-label={`Portal for ${company.name}`}
                    checked={company.inPortal}
                    disabled={archived || form.processing}
                    onChange={(event) => save(company.atDesk, event.target.checked)}
                />
            </TableCell>
            {canManageLinks && (
                <TableCell>
                    <RemoveCompany name={company.name} url={url} />
                </TableCell>
            )}
        </TableRow>
    );
}

function RemoveCompany({ name, url }: { name: string; url: string }) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="ghost" size="sm" aria-label={`Remove ${name}`} />}>
                Remove
            </DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Remove {name} from this rate?</DialogTitle>
                    <DialogDescription>
                        This company will lose access to the rate for new bookings. Existing bookings keep their prices.
                    </DialogDescription>
                </DialogHeader>
                <Form action={url} method="delete" onSuccess={() => setOpen(false)} options={{ preserveScroll: true }}>
                    {({ errors, processing }) => (
                        <>
                            {errors.company_access && (
                                <p role="alert" className="text-sm text-destructive-foreground">
                                    {errors.company_access}
                                </p>
                            )}
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
                                <Button
                                    type="submit"
                                    variant="destructive"
                                    loading={processing}
                                    render={<BaseButton focusableWhenDisabled />}
                                >
                                    Remove company
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
