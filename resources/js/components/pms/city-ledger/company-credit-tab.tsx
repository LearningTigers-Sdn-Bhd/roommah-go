import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { PaymentModeCards } from '@/components/pms/city-ledger/payment-mode-cards';
import type { AgentPaymentDefaults, CompanyDetail, CompanyUrls } from '@/components/pms/city-ledger/types';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';

export function CompanyCreditTab({
    company,
    agentPaymentDefaults,
    canManage,
    currency,
    urls,
}: {
    company: CompanyDetail;
    agentPaymentDefaults: AgentPaymentDefaults | null;
    canManage: boolean;
    currency: string;
    urls: CompanyUrls;
}) {
    const [directBill, setDirectBill] = useState(company.directBillEnabled);
    const [paysCollectedTaxes, setPaysCollectedTaxes] = useState(company.paysCollectedTaxes);
    const [scheduleEnabled, setScheduleEnabled] = useState(company.paymentScheduleEnabled);
    const [creditLimit, setCreditLimit] = useState(company.creditLimit ?? '');
    const [termsDays, setTermsDays] = useState(company.paymentTermsDays?.toString() ?? '');
    const [depositPct, setDepositPct] = useState(company.agentDepositPercent?.toString() ?? '');
    const [depositHrs, setDepositHrs] = useState(company.agentDepositHours?.toString() ?? '');
    const [fullDays, setFullDays] = useState(company.agentFullPaymentDays?.toString() ?? '');

    return (
        <Card>
            <CardHeader>
                <CardTitle>Credit and payment terms</CardTitle>
                <CardDescription>
                    Choose whether stays are billed to this company account or paid per booking.
                </CardDescription>
            </CardHeader>
            <CardContent className="grid gap-5">
                <dl className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    {(
                        [
                            ['Open AR', company.credit.openAr],
                            ['Open folios', company.credit.openFolios],
                            ['Exposure', company.credit.exposure],
                            ['Headroom', company.credit.headroom],
                        ] as const
                    ).map(([label, amount]) => (
                        <div key={label}>
                            <dt className="text-sm text-muted-foreground">{label}</dt>
                            <dd className="font-medium tabular-nums">
                                {amount === null ? 'No limit' : `${currency} ${amount}`}
                            </dd>
                        </div>
                    ))}
                </dl>
                <Separator />
                <Form
                    action={urls.saveCredit}
                    method="put"
                    transform={() => ({
                        direct_bill_enabled: directBill,
                        pays_collected_taxes: paysCollectedTaxes,
                        credit_limit: creditLimit.trim() === '' ? null : creditLimit.trim(),
                        payment_terms_days: termsDays.trim() === '' ? null : Number(termsDays),
                        payment_schedule_enabled: scheduleEnabled,
                        agent_deposit_percent: depositPct.trim() === '' ? null : Number(depositPct),
                        agent_deposit_hours: depositHrs.trim() === '' ? null : Number(depositHrs),
                        agent_full_payment_days: fullDays.trim() === '' ? null : Number(fullDays),
                    })}
                    className="grid max-w-2xl gap-5"
                >
                    {({ errors, processing }) => (
                        <>
                            <PaymentModeCards
                                directBill={directBill}
                                onDirectBillChange={setDirectBill}
                                paysCollectedTaxes={paysCollectedTaxes}
                                onPaysCollectedTaxesChange={setPaysCollectedTaxes}
                                disabled={!canManage}
                            />
                            <Separator />
                            {directBill ? (
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="credit-limit">Credit limit ({currency})</Label>
                                        <Input
                                            id="credit-limit"
                                            inputMode="decimal"
                                            disabled={!canManage}
                                            placeholder="No limit"
                                            value={creditLimit}
                                            onChange={(e) => setCreditLimit(e.target.value)}
                                        />
                                        {errors.credit_limit && (
                                            <p role="alert" className="text-xs text-destructive-foreground">
                                                {errors.credit_limit}
                                            </p>
                                        )}
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="payment-terms-days">Payment terms (days)</Label>
                                        <Input
                                            id="payment-terms-days"
                                            type="number"
                                            min={0}
                                            max={365}
                                            disabled={!canManage}
                                            placeholder="Due on issue"
                                            value={termsDays}
                                            onChange={(e) => setTermsDays(e.target.value)}
                                        />
                                        {errors.payment_terms_days && (
                                            <p role="alert" className="text-xs text-destructive-foreground">
                                                {errors.payment_terms_days}
                                            </p>
                                        )}
                                    </div>
                                </div>
                            ) : (
                                <div className="grid gap-4">
                                    <label className="flex items-start gap-2.5 text-sm">
                                        <input
                                            type="checkbox"
                                            className="mt-1 size-4 accent-primary"
                                            checked={scheduleEnabled}
                                            disabled={!canManage}
                                            onChange={(e) => setScheduleEnabled(e.target.checked)}
                                        />
                                        <span className="grid gap-0.5">
                                            <span className="font-medium">Payment schedule</span>
                                            <span className="text-xs text-muted-foreground">
                                                {agentPaymentDefaults
                                                    ? `Empty fields follow the property default (${agentPaymentDefaults.depositPercent}% within ${agentPaymentDefaults.depositHours}h, full payment ${agentPaymentDefaults.fullPaymentDays} days before arrival).`
                                                    : 'Require a deposit and balance before arrival for per-booking stays.'}
                                            </span>
                                        </span>
                                    </label>
                                    {scheduleEnabled && (
                                        <div className="grid gap-4 sm:grid-cols-3">
                                            <div className="grid gap-1.5">
                                                <Label htmlFor="agent-deposit-pct">Deposit (%)</Label>
                                                <Input
                                                    id="agent-deposit-pct"
                                                    type="number"
                                                    min={1}
                                                    max={100}
                                                    disabled={!canManage}
                                                    placeholder={
                                                        agentPaymentDefaults?.depositPercent.toString() ?? '50'
                                                    }
                                                    value={depositPct}
                                                    onChange={(e) => setDepositPct(e.target.value)}
                                                />
                                            </div>
                                            <div className="grid gap-1.5">
                                                <Label htmlFor="agent-deposit-hrs">Deposit due within (hours)</Label>
                                                <Input
                                                    id="agent-deposit-hrs"
                                                    type="number"
                                                    min={1}
                                                    max={8760}
                                                    disabled={!canManage}
                                                    placeholder={agentPaymentDefaults?.depositHours.toString() ?? '72'}
                                                    value={depositHrs}
                                                    onChange={(e) => setDepositHrs(e.target.value)}
                                                />
                                            </div>
                                            <div className="grid gap-1.5">
                                                <Label htmlFor="agent-full-days">Full payment (days before)</Label>
                                                <Input
                                                    id="agent-full-days"
                                                    type="number"
                                                    min={1}
                                                    max={365}
                                                    disabled={!canManage}
                                                    placeholder={
                                                        agentPaymentDefaults?.fullPaymentDays.toString() ?? '30'
                                                    }
                                                    value={fullDays}
                                                    onChange={(e) => setFullDays(e.target.value)}
                                                />
                                            </div>
                                        </div>
                                    )}
                                    {errors.agent_deposit_percent && (
                                        <p role="alert" className="text-xs text-destructive-foreground">
                                            {errors.agent_deposit_percent}
                                        </p>
                                    )}
                                </div>
                            )}
                            {canManage && (
                                <div>
                                    <Button type="submit" loading={processing}>
                                        Save credit settings
                                    </Button>
                                </div>
                            )}
                        </>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}
