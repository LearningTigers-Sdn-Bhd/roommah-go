import { Form, Head, Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type TemplateRow = {
    kind: string;
    label: string;
    sentWhen: string;
    subject: string;
    body: string;
    isCustom: boolean;
};

type Props = {
    templates: TemplateRow[];
    placeholders: string[];
    baseUrl: string;
};

export default function SettingsEmails({ templates, placeholders, baseUrl }: Props) {
    return (
        <AppLayout
            title="Guest emails"
            actions={
                <Link
                    href={`${baseUrl}/settings/mail-log`}
                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                >
                    Mail log
                </Link>
            }
        >
            <Head title="Guest emails" />

            <Card>
                <CardHeader>
                    <CardTitle>Available placeholders</CardTitle>
                    <CardDescription>Use only these placeholders in subject and body text.</CardDescription>
                </CardHeader>
                <CardContent className="flex flex-wrap gap-2">
                    {placeholders.map((p) => (
                        <Badge key={p} variant="outline" className="font-mono text-xs">
                            {p}
                        </Badge>
                    ))}
                </CardContent>
            </Card>

            <div className="flex flex-col gap-4">
                {templates.map((tpl) => (
                    <Card key={tpl.kind}>
                        <CardHeader className="flex flex-row items-center justify-between gap-2">
                            <div>
                                <CardTitle>{tpl.label}</CardTitle>
                                <CardDescription>{tpl.sentWhen}</CardDescription>
                            </div>
                            <Badge variant={tpl.isCustom ? 'default' : 'outline'}>
                                {tpl.isCustom ? 'Edited' : 'Default'}
                            </Badge>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-3">
                            <Form
                                action={`${baseUrl}/settings/emails/${tpl.kind}`}
                                method="put"
                                className="flex flex-col gap-3"
                            >
                                {({ processing, errors }) => (
                                    <>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor={`subject-${tpl.kind}`}>Subject</Label>
                                            <Input
                                                id={`subject-${tpl.kind}`}
                                                name="subject"
                                                defaultValue={tpl.subject}
                                                required
                                            />
                                            {errors.subject && (
                                                <p className="text-xs text-destructive">{errors.subject}</p>
                                            )}
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor={`body-${tpl.kind}`}>Message</Label>
                                            <textarea
                                                id={`body-${tpl.kind}`}
                                                name="body"
                                                rows={4}
                                                defaultValue={tpl.body}
                                                required
                                                className="w-full rounded-md border bg-background px-3 py-2 text-sm"
                                            />
                                            {errors.body && <p className="text-xs text-destructive">{errors.body}</p>}
                                        </div>
                                        <div className="flex items-center justify-end gap-2">
                                            <Button type="submit" size="sm" loading={processing}>
                                                Save template
                                            </Button>
                                        </div>
                                    </>
                                )}
                            </Form>
                            {tpl.isCustom && (
                                <Form action={`${baseUrl}/settings/emails/${tpl.kind}`} method="delete">
                                    {({ processing }) => (
                                        <Button type="submit" size="sm" variant="outline" loading={processing}>
                                            Reset to default
                                        </Button>
                                    )}
                                </Form>
                            )}
                        </CardContent>
                    </Card>
                ))}
            </div>
        </AppLayout>
    );
}
