import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { AccountingNav } from '@/components/pms/accounting/accounting-nav';
import { CommissionField, FinanceFormErrors, FinanceSelect } from '@/components/pms/commissions/commission-fields';
import { formatInvoiceTime } from '@/components/pms/einvoice/einvoice-labels';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    connection: {
        sandbox: boolean;
        enabled: boolean;
        push_company_billing: boolean;
        company_billing_since: string | null;
        guest_account_code: string;
        last_error: string | null;
        last_tested_at: string | null;
    };
    setupStatus: string;
    hasCredentials: boolean;
    serverConfigured: boolean;
    base: string;
};

export default function Connection({ connection, setupStatus, hasCredentials, serverConfigured, base }: Props) {
    const [journals, setJournals] = useState(connection.enabled);
    const [billing, setBilling] = useState(connection.push_company_billing);

    return (
        <AppLayout title="Accounting">
            <AccountingNav base={base} active="connection" status={setupStatus} />
            <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(14rem,22rem)]">
                <Card>
                    <CardHeader>
                        <CardTitle>Bukku connection</CardTitle>
                        <CardDescription>Send one draft journal for each closed business date.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <Form
                            action={base}
                            method="put"
                            className="grid gap-4"
                            resetOnSuccess={['access_token', 'subdomain']}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <FinanceSelect
                                        label="Environment"
                                        name="environment"
                                        defaultValue={connection.sandbox ? 'sandbox' : 'live'}
                                    >
                                        <option value="sandbox">Bukku staging</option>
                                        <option value="live">Bukku live</option>
                                    </FinanceSelect>
                                    <CommissionField
                                        label="Company subdomain"
                                        name="subdomain"
                                        placeholder={hasCredentials ? 'Company subdomain saved' : 'e.g. seaview'}
                                        type="password"
                                        autoComplete="off"
                                    />
                                    <CommissionField
                                        label="Access token"
                                        name="access_token"
                                        type="password"
                                        autoComplete="off"
                                        placeholder={hasCredentials ? 'Access token saved' : 'Enter access token'}
                                    />
                                    <CommissionField
                                        label="Guest ledger account code"
                                        name="guest_account_code"
                                        defaultValue={connection.guest_account_code}
                                        maxLength={40}
                                    />
                                    <label className="text-sm">
                                        <input
                                            name="enabled"
                                            type="checkbox"
                                            value="true"
                                            checked={journals}
                                            onChange={(event) => {
                                                const checked = event.currentTarget.checked;
                                                setJournals(checked);
                                                if (!checked) setBilling(false);
                                            }}
                                        />{' '}
                                        Push journals after night audit
                                    </label>
                                    <div className="grid gap-1">
                                        <label className="text-sm">
                                            <input
                                                name="push_company_billing"
                                                type="checkbox"
                                                value="true"
                                                checked={journals && billing}
                                                disabled={!journals}
                                                onChange={(event) => setBilling(event.currentTarget.checked)}
                                                aria-describedby="company-billing-help"
                                            />{' '}
                                            Also send company invoices and payments
                                        </label>
                                        <p className="text-sm text-muted-foreground" id="company-billing-help">
                                            {connection.company_billing_since
                                                ? `Sync starts from business date ${connection.company_billing_since}.`
                                                : 'Requires automatic journals. The current business date sets the start date.'}
                                        </p>
                                    </div>
                                    <FinanceFormErrors errors={errors} />
                                    <Button className="justify-self-start" type="submit" disabled={processing}>
                                        Save connection
                                    </Button>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Connection status</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-3 text-sm">
                        {!serverConfigured && (
                            <p>
                                Bukku is unavailable for this environment. Ask a platform administrator to configure the
                                API URL.
                            </p>
                        )}
                        {!hasCredentials && <p>Save an access token and company subdomain to test the connection.</p>}
                        {connection.last_tested_at && (
                            <p>Last checked {formatInvoiceTime(connection.last_tested_at)}.</p>
                        )}
                        {connection.last_error && (
                            <p className="text-destructive" role="alert">
                                {connection.last_error}
                            </p>
                        )}
                        <Form action={`${base}/connection-tests`} method="post">
                            {({ errors, processing }) => (
                                <>
                                    <Button
                                        type="submit"
                                        variant="outline"
                                        disabled={processing || !hasCredentials || !serverConfigured}
                                    >
                                        Test connection
                                    </Button>
                                    <FinanceFormErrors errors={errors} />
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
