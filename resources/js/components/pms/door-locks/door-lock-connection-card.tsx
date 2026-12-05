import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

export type DoorLockConnectionData = {
    username: string;
    enabled: boolean;
    passcodeMode: string;
    passcodeLength: number;
    issueTiming: string;
    lastTestedAt: string | null;
    lastError: string | null;
};

type Props = {
    connection: DoorLockConnectionData | null;
    modeOptions: EnumOption[];
    timingOptions: EnumOption[];
    connectionUrl: string;
    canManage: boolean;
    disabledReason: string | null;
};

export function DoorLockConnectionCard({
    connection,
    modeOptions,
    timingOptions,
    connectionUrl,
    canManage,
    disabledReason,
}: Props) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>TTLock account</CardTitle>
                <CardDescription>
                    Password is used once to exchange OAuth tokens and never stored. Tokens and passcodes are encrypted
                    at rest.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <Form action={connectionUrl} method="put" className="grid gap-4 sm:grid-cols-2">
                    {({ processing, errors }) => (
                        <>
                            <div className="flex flex-col gap-1">
                                <Label htmlFor="ttlock_username">TTLock username</Label>
                                <Input
                                    id="ttlock_username"
                                    name="username"
                                    defaultValue={connection?.username ?? ''}
                                    disabled={!canManage}
                                    required
                                />
                                {errors.username && <p className="text-xs text-destructive">{errors.username}</p>}
                            </div>
                            <div className="flex flex-col gap-1">
                                <Label htmlFor="ttlock_password">
                                    Password {connection ? '(leave blank to keep tokens)' : '(used once)'}
                                </Label>
                                <Input
                                    id="ttlock_password"
                                    name="password"
                                    type="password"
                                    disabled={!canManage}
                                    required={!connection}
                                />
                            </div>
                            <div className="flex flex-col gap-1">
                                <Label htmlFor="passcode_mode">Passcode mode</Label>
                                <Select
                                    name="passcode_mode"
                                    items={modeOptions}
                                    defaultValue={connection?.passcodeMode ?? 'generated'}
                                    disabled={!canManage}
                                >
                                    <SelectTrigger id="passcode_mode">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {modeOptions.map((opt) => (
                                            <SelectItem key={opt.value} value={opt.value}>
                                                {opt.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            <div className="flex flex-col gap-1">
                                <Label htmlFor="issue_timing">Issue timing</Label>
                                <Select
                                    name="issue_timing"
                                    items={timingOptions}
                                    defaultValue={connection?.issueTiming ?? 'at_check_in'}
                                    disabled={!canManage}
                                >
                                    <SelectTrigger id="issue_timing">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectPopup>
                                        {timingOptions.map((opt) => (
                                            <SelectItem key={opt.value} value={opt.value}>
                                                {opt.label}
                                            </SelectItem>
                                        ))}
                                    </SelectPopup>
                                </Select>
                            </div>
                            <div className="flex flex-col gap-1">
                                <Label htmlFor="passcode_length">Custom PIN length (4–9)</Label>
                                <Input
                                    id="passcode_length"
                                    name="passcode_length"
                                    type="number"
                                    min={4}
                                    max={9}
                                    defaultValue={connection?.passcodeLength ?? 6}
                                    disabled={!canManage}
                                />
                            </div>
                            <div className="flex items-end">
                                <label className="flex items-center gap-2 text-sm">
                                    <input
                                        type="checkbox"
                                        name="enabled"
                                        value="1"
                                        defaultChecked={connection?.enabled ?? true}
                                        disabled={!canManage}
                                    />
                                    Issue guest passcodes automatically
                                </label>
                            </div>
                            {canManage && (
                                <div className="flex justify-end sm:col-span-2">
                                    <Button
                                        type="submit"
                                        disabled={Boolean(disabledReason)}
                                        title={disabledReason ?? undefined}
                                        loading={processing}
                                    >
                                        Save TTLock connection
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
