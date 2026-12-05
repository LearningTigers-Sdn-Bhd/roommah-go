import { Form, Link } from '@inertiajs/react';

import { CommissionField, FinanceFormErrors, FinanceSelect } from '@/components/pms/commissions/commission-fields';
import { formatInvoiceTime } from '@/components/pms/einvoice/einvoice-labels';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

const supplierFields = [
    ['supplier_name', 'Registered business name'],
    ['supplier_tin', 'Supplier tax number'],
    ['supplier_brn', 'Business registration number'],
    ['msic', 'MSIC code'],
    ['business_description', 'Business description'],
    ['supplier_street', 'Street address'],
    ['supplier_city', 'City'],
    ['supplier_postcode', 'Postcode'],
    ['supplier_state', 'State'],
    ['supplier_email', 'Email address'],
    ['supplier_phone', 'Telephone'],
    ['sst_number', 'SST registration number'],
    ['tourism_tax_number', 'Tourism tax registration number'],
] as const;

type SettingsData = {
    enabled: boolean;
    send_on_close: boolean;
    consolidate: boolean;
    sandbox: boolean;
    last_tested_at: string | null;
} & Record<(typeof supplierFields)[number][0], string>;

type Props = {
    settings: SettingsData;
    ready: boolean;
    missing: string[] | null;
    hasCredentials: boolean;
    serverConfigured: boolean;
    canManage: boolean;
    action: string;
    registerUrl: string;
};

export default function Settings({
    settings,
    ready,
    missing,
    hasCredentials,
    serverConfigured,
    canManage,
    action,
    registerUrl,
}: Props) {
    return (
        <AppLayout title="E-invoicing settings">
            <Link href={registerUrl} className="text-sm underline">
                E-invoice register
            </Link>
            <Card>
                <CardHeader>
                    <CardTitle>{ready ? 'Ready to send' : 'E-invoicing is off'}</CardTitle>
                </CardHeader>
                <CardContent className="grid gap-3 text-sm">
                    {!serverConfigured && (
                        <p>
                            MyInvois is unavailable for this environment. Ask a platform administrator to configure the
                            API URL.
                        </p>
                    )}
                    {!hasCredentials && (
                        <p>Save the client credentials and signing material before enabling e-invoicing.</p>
                    )}
                    {!!missing?.length && (
                        <p>Complete these supplier details to send documents: {missing.join(', ')}.</p>
                    )}
                    {settings.last_tested_at && (
                        <p>Connection last checked {formatInvoiceTime(settings.last_tested_at)}.</p>
                    )}
                    {canManage && (
                        <Form action={`${action}/connection-tests`} method="post">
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
                    )}
                </CardContent>
            </Card>
            {canManage && (
                <Form
                    action={action}
                    method="put"
                    className="grid gap-4"
                    resetOnSuccess={['client_id', 'client_secret', 'certificate', 'signing_key']}
                >
                    {({ errors, processing }) => (
                        <>
                            <Card>
                                <CardHeader>
                                    <CardTitle>Sending</CardTitle>
                                </CardHeader>
                                <CardContent className="grid gap-2 text-sm">
                                    <label>
                                        <input
                                            type="checkbox"
                                            name="enabled"
                                            value="true"
                                            defaultChecked={settings.enabled}
                                        />{' '}
                                        Enable e-invoicing
                                    </label>
                                    <label>
                                        <input
                                            type="checkbox"
                                            name="send_on_close"
                                            value="true"
                                            defaultChecked={settings.send_on_close}
                                        />{' '}
                                        Send on folio close for guests with their own tax number
                                    </label>
                                    <label>
                                        <input
                                            type="checkbox"
                                            name="consolidate"
                                            value="true"
                                            defaultChecked={settings.consolidate}
                                        />{' '}
                                        Run the monthly summary automatically
                                    </label>
                                </CardContent>
                            </Card>
                            <Card>
                                <CardHeader>
                                    <CardTitle>MyInvois connection</CardTitle>
                                </CardHeader>
                                <CardContent className="grid gap-3">
                                    <FinanceSelect
                                        label="Environment"
                                        name="environment"
                                        defaultValue={settings.sandbox ? 'sandbox' : 'live'}
                                    >
                                        <option value="sandbox">LHDN sandbox</option>
                                        <option value="live">LHDN live</option>
                                    </FinanceSelect>
                                    <label className="text-sm">
                                        <input type="checkbox" name="confirm_live" value="true" /> Confirm switching to
                                        live filing
                                    </label>
                                    <CommissionField
                                        label="Client ID"
                                        name="client_id"
                                        type="password"
                                        autoComplete="off"
                                        placeholder="Leave blank to keep saved ID"
                                    />
                                    <CommissionField
                                        label="Client secret"
                                        name="client_secret"
                                        type="password"
                                        autoComplete="off"
                                        placeholder="Leave blank to keep saved secret"
                                    />
                                    <label className="grid gap-1.5 text-sm">
                                        X.509 certificate (PEM)
                                        <textarea
                                            name="certificate"
                                            rows={3}
                                            className="rounded-lg border bg-background p-2 font-mono"
                                            spellCheck={false}
                                            defaultValue=""
                                        />
                                    </label>
                                    <label className="grid gap-1.5 text-sm">
                                        RSA private key (PEM)
                                        <textarea
                                            name="signing_key"
                                            rows={3}
                                            className="rounded-lg border bg-background p-2 font-mono"
                                            spellCheck={false}
                                            defaultValue=""
                                        />
                                    </label>
                                </CardContent>
                            </Card>
                            <Card>
                                <CardHeader>
                                    <CardTitle>Supplier details</CardTitle>
                                </CardHeader>
                                <CardContent className="grid gap-3 sm:grid-cols-2">
                                    {supplierFields.map(([name, label]) => (
                                        <CommissionField
                                            key={name}
                                            name={name}
                                            label={label}
                                            defaultValue={settings[name]}
                                        />
                                    ))}
                                </CardContent>
                            </Card>
                            <FinanceFormErrors errors={errors} />
                            <Button className="justify-self-start" type="submit" disabled={processing}>
                                Save settings
                            </Button>
                        </>
                    )}
                </Form>
            )}
        </AppLayout>
    );
}
