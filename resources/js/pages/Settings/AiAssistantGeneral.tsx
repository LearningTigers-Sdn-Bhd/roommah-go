import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';

import { AiAssistantShell } from '@/components/pms/ai-assistant/ai-assistant-shell';
import type { AiAssistantStatus } from '@/components/pms/ai-assistant/types';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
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
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

type GeneralSettings = {
    hasKey: boolean;
    capUsd: string | null;
    handoverMessage: string | null;
    defaultHandoverMessage: string;
};

type Props = {
    base: string;
    settings: GeneralSettings;
    status: AiAssistantStatus;
};

export default function AiAssistantGeneral({ base, settings, status }: Props) {
    return (
        <>
            <Head title="AI assistant · General" />
            <AiAssistantShell base={base} activeTab="general" status={status}>
                <div className="flex flex-col gap-6">
                    <Card>
                        <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-3">
                            <div className="flex flex-col gap-1">
                                <CardTitle>OpenAI API key</CardTitle>
                                <CardDescription>
                                    Your property pays OpenAI directly for every chat. We test the key when you save it.
                                </CardDescription>
                            </div>
                            {settings.hasKey && <RemoveKeyDialog url={`${base}/key`} />}
                        </CardHeader>
                        <CardContent>
                            <Form action={`${base}/key`} method="put" resetOnSuccess className="flex flex-col gap-3">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="ai-openai-key">{settings.hasKey ? 'New key' : 'Key'}</Label>
                                            <div className="flex flex-wrap gap-2">
                                                <Input
                                                    id="ai-openai-key"
                                                    name="key"
                                                    type="password"
                                                    autoComplete="off"
                                                    placeholder="sk-proj-..."
                                                    className="min-w-0 flex-1"
                                                    required
                                                />
                                                <Button type="submit" loading={processing}>
                                                    Save key
                                                </Button>
                                            </div>
                                            <p className="text-xs text-muted-foreground">
                                                Stored encrypted and never shown again. Create one at
                                                platform.openai.com.
                                            </p>
                                            {errors.key && (
                                                <p className="text-sm text-destructive-foreground">{errors.key}</p>
                                            )}
                                        </div>
                                    </>
                                )}
                            </Form>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Monthly cap</CardTitle>
                            <CardDescription>
                                At the cap, the assistant stops calling OpenAI and hands every chat to staff until next
                                month.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Form action={`${base}/monthly-cap`} method="put" className="flex flex-col gap-3">
                                {({ errors, processing }) => (
                                    <div className="flex flex-col gap-1.5">
                                        <Label htmlFor="cap-usd">Monthly cap (USD)</Label>
                                        <div className="flex flex-wrap gap-2">
                                            <Input
                                                id="cap-usd"
                                                name="cap_usd"
                                                type="number"
                                                min={0.01}
                                                step="0.01"
                                                defaultValue={settings.capUsd ?? ''}
                                                placeholder="20.00"
                                                className="max-w-xs tabular-nums"
                                            />
                                            <Button type="submit" loading={processing}>
                                                Save cap
                                            </Button>
                                        </div>
                                        <p className="text-xs text-muted-foreground">
                                            OpenAI bills in US dollars. Leave blank for no cap.
                                        </p>
                                        {errors.cap_usd && (
                                            <p className="text-sm text-destructive-foreground">{errors.cap_usd}</p>
                                        )}
                                    </div>
                                )}
                            </Form>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Handover message</CardTitle>
                            <CardDescription>
                                Guests see this when the assistant cannot help and passes the chat to staff.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Form action={`${base}/handover-message`} method="put" className="flex flex-col gap-3">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="flex flex-col gap-1.5">
                                            <Label htmlFor="handover-message">Message</Label>
                                            <textarea
                                                id="handover-message"
                                                name="handover_message"
                                                rows={3}
                                                maxLength={2000}
                                                defaultValue={settings.handoverMessage ?? ''}
                                                placeholder={settings.defaultHandoverMessage}
                                                className="rounded-lg border bg-background px-3 py-2 text-sm"
                                            />
                                            <p className="text-xs text-muted-foreground">
                                                Leave blank to use the default message shown above.
                                            </p>
                                            {errors.handover_message && (
                                                <p className="text-sm text-destructive-foreground">
                                                    {errors.handover_message}
                                                </p>
                                            )}
                                        </div>
                                        <div className="flex justify-end">
                                            <Button type="submit" loading={processing}>
                                                Save message
                                            </Button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        </CardContent>
                    </Card>
                </div>
            </AiAssistantShell>
        </>
    );
}

function RemoveKeyDialog({ url }: { url: string }) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="outline" size="sm" />}>Remove key</DialogTrigger>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Remove the OpenAI key?</DialogTitle>
                    <DialogDescription>
                        The assistant stops answering everywhere until you save a new key.
                    </DialogDescription>
                </DialogHeader>
                <Form action={url} method="delete" onSuccess={() => setOpen(false)}>
                    {({ processing }) => (
                        <DialogFooter>
                            <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
                            <Button type="submit" variant="destructive" loading={processing}>
                                Remove key
                            </Button>
                        </DialogFooter>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
