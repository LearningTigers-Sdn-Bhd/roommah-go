import { Form, Head, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type TermsDoc = { id: number; name: string; is_default: boolean };
type LocaleOption = { value: string; label: string };

type Props = {
    documents: TermsDoc[];
    document: TermsDoc;
    locale: string;
    locales: LocaleOption[];
    terms: { id: number; title: string; body: string; version: number };
    checklistLines: string;
    baseUrl: string;
    updateUrl: string;
    createDocumentUrl: string;
};

export default function SettingsRegistrationCard({
    documents,
    document,
    locale,
    locales,
    terms,
    checklistLines,
    baseUrl,
    updateUrl,
    createDocumentUrl,
}: Props) {
    return (
        <AppLayout title="Registration card terms">
            <Head title="Registration card terms" />

            <div className="flex flex-col gap-4">
                <Card>
                    <CardHeader>
                        <CardTitle>Terms documents</CardTitle>
                        <CardDescription>
                            Link custom documents to specific unit types. Unit types without one use Standard.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-wrap items-center justify-between gap-3">
                        <div className="flex flex-wrap gap-2">
                            {documents.map((doc) => (
                                <Link
                                    key={doc.id}
                                    href={`${baseUrl}?document_id=${doc.id}&locale=${locale}`}
                                    className={buttonVariants({
                                        size: 'sm',
                                        variant: doc.id === document.id ? 'default' : 'outline',
                                    })}
                                >
                                    {doc.name}
                                    {doc.is_default ? ' (Default)' : ''}
                                </Link>
                            ))}
                        </div>
                        <Form action={createDocumentUrl} method="post" className="flex items-center gap-2">
                            {({ processing }) => (
                                <>
                                    <Input
                                        name="name"
                                        placeholder="New document (e.g. Dorm)"
                                        required
                                        className="w-52"
                                    />
                                    <Button type="submit" size="sm" variant="outline" loading={processing}>
                                        Add document
                                    </Button>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                        <div>
                            <CardTitle>
                                {document.name} · v{terms.version}
                            </CardTitle>
                            <CardDescription>
                                Saving publishes a new version for this language. Previously signed cards keep their
                                frozen snapshot.
                            </CardDescription>
                        </div>
                        <div className="flex gap-1">
                            {locales.map((item) => (
                                <Link
                                    key={item.value}
                                    href={`${baseUrl}?document_id=${document.id}&locale=${item.value}`}
                                    className={buttonVariants({
                                        size: 'sm',
                                        variant: item.value === locale ? 'default' : 'outline',
                                    })}
                                >
                                    {item.label}
                                </Link>
                            ))}
                        </div>
                    </CardHeader>
                    <CardContent>
                        <Form
                            key={`${document.id}-${locale}-${terms.version}`}
                            action={updateUrl}
                            method="put"
                            className="flex flex-col gap-4"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <input type="hidden" name="document_id" value={document.id} />
                                    <input type="hidden" name="locale" value={locale} />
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
            </div>
        </AppLayout>
    );
}
