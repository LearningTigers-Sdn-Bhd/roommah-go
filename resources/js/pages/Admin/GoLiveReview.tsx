import { Form, Head, Link } from '@inertiajs/react';

import type { SetupProgress } from '@/components/pms/onboarding/progress';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';
import type { EnumOption } from '@/types/pms';

type Props = {
    property: {
        name: string;
        code: string;
        city: string | null;
        address: string | null;
        country: string;
        currency: string;
    };
    submitter: string;
    submittedAt: string;
    openingDate: string;
    reviewId: number;
    progress: SetupProgress;
    decisionUrl: string;
    plannedChannels: EnumOption[];
};

export default function GoLiveReview({
    property,
    submitter,
    submittedAt,
    openingDate,
    reviewId,
    progress,
    decisionUrl,
    plannedChannels,
}: Props) {
    const address = [property.address, property.city, property.country].filter(Boolean).join(', ');
    return (
        <AppLayout
            title="Review go-live"
            actions={
                <Link href="/admin/properties" className={buttonVariants({ variant: 'outline' })}>
                    Properties
                </Link>
            }
        >
            <Head title="Review go-live" />
            <div className="grid gap-6 md:grid-cols-2">
                <Card>
                    <CardHeader>
                        <CardTitle>{property.name}</CardTitle>
                        <CardDescription>
                            {property.code} · {property.currency}
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        <div>
                            <p>{address}</p>
                            <p className="text-sm text-muted-foreground">
                                Submitted by {submitter} on {submittedAt}
                            </p>
                        </div>
                        {plannedChannels.length > 0 && (
                            <p className="text-sm text-muted-foreground">
                                Planned channels {plannedChannels.map((channel) => channel.label).join(', ')}
                            </p>
                        )}
                        <ul className="divide-y">
                            {progress.steps
                                .filter((step) => step.required)
                                .map((step) => (
                                    <li key={step.key} className="flex justify-between gap-3 py-2 text-sm">
                                        <span>{step.title}</span>
                                        <span className="text-muted-foreground">
                                            {step.complete ? 'Complete' : 'Incomplete'}
                                        </span>
                                    </li>
                                ))}
                        </ul>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Go-live decision</CardTitle>
                        <CardDescription>
                            Approval opens the property’s business date in its local time zone. The owner receives the
                            decision by email.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-6">
                        <Form action={decisionUrl} method="post" className="flex flex-col gap-3">
                            {({ processing, errors }) => (
                                <>
                                    <input type="hidden" name="review_id" value={reviewId} />
                                    <input type="hidden" name="decision" value="approved" />
                                    <p className="text-sm tabular-nums">Opening date {openingDate}</p>
                                    {errors.review_id && (
                                        <p role="alert" className="text-sm text-destructive-foreground">
                                            {errors.review_id}
                                        </p>
                                    )}
                                    <Button
                                        type="submit"
                                        loading={processing}
                                        disabled={progress.percent !== 100}
                                        className="self-start"
                                    >
                                        Approve go-live
                                    </Button>
                                </>
                            )}
                        </Form>
                        <Form action={decisionUrl} method="post" className="flex flex-col gap-3">
                            {({ processing, errors }) => (
                                <>
                                    <input type="hidden" name="review_id" value={reviewId} />
                                    <input type="hidden" name="decision" value="rejected" />
                                    <Label htmlFor="review-reason">What does the owner need to change?</Label>
                                    <textarea
                                        id="review-reason"
                                        name="reason"
                                        required
                                        rows={4}
                                        maxLength={2000}
                                        className="w-full rounded-md border bg-background px-3 py-2 text-sm"
                                    />
                                    {(errors.reason || errors.review_id) && (
                                        <p role="alert" className="text-sm text-destructive-foreground">
                                            {errors.reason || errors.review_id}
                                        </p>
                                    )}
                                    <Button type="submit" variant="outline" loading={processing} className="self-start">
                                        Send back for changes
                                    </Button>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
