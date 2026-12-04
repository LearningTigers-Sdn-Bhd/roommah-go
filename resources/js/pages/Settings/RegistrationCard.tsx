import { Form, Head } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    terms: { id: number; title: string; body: string; version: number };
    checklistLines: string;
    updateUrl: string;
};

export default function SettingsRegistrationCard({ terms, checklistLines, updateUrl }: Props) {
    return (
        <AppLayout title="Registration card terms">
            <Head title="Registration card terms" />

            <Card>
                <CardHeader>
                    <CardTitle>House rules and checklist (v{terms.version})</CardTitle>
                    <CardDescription>
                        Saving publishes a new version. Previously signed cards keep their frozen snapshot.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={updateUrl} method="put" className="flex flex-col gap-4">
                        {({ processing, errors }) => (
                            <>
                                <div className="flex flex-col gap-1">
                                    <Label htmlFor="terms_title">Title</Label>
                                    <Input id="terms_title" name="title" defaultValue={terms.title} required />
                                    {errors.title && <p className="text-xs text-destructive">{errors.title}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <Label htmlFor="terms_body">House rules</Label>
                                    <textarea
                                        id="terms_body"
                                        name="body"
                                        rows={5}
                                        defaultValue={terms.body}
                                        required
                                        className="w-full rounded-md border bg-background px-3 py-2 text-sm"
                                    />
                                    {errors.body && <p className="text-xs text-destructive">{errors.body}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <Label htmlFor="checklist_lines">Required checkboxes (one per line)</Label>
                                    <textarea
                                        id="checklist_lines"
                                        name="checklist_lines"
                                        rows={4}
                                        defaultValue={checklistLines}
                                        required
                                        className="w-full rounded-md border bg-background px-3 py-2 text-sm"
                                    />
                                    {errors.checklist_lines && (
                                        <p className="text-xs text-destructive">{errors.checklist_lines}</p>
                                    )}
                                </div>
                                <div className="flex justify-end">
                                    <Button type="submit" loading={processing}>
                                        Publish new terms version
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
