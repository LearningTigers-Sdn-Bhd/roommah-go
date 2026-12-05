import { Form, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';

export type GoLiveReview = {
    id: number;
    decision: 'approved' | 'rejected' | 'withdrawn' | null;
    reason: string | null;
};

export function OwnerReview({
    baseUrl,
    ready,
    review,
}: {
    baseUrl: string;
    ready: boolean;
    review: GoLiveReview | null;
}) {
    if (review && review.decision === null) {
        return (
            <>
                <p className="font-medium">Waiting for approval</p>
                <p className="text-sm text-muted-foreground">
                    We’ll email you when the review is complete. You can still edit your setup while you wait.
                </p>
                <Form action={`${baseUrl}/go-live`} method="delete" className="flex flex-col gap-2">
                    {({ processing, errors }) => (
                        <>
                            <input type="hidden" name="review_id" value={review.id} />
                            {errors.review_id && (
                                <p role="alert" className="text-sm text-destructive-foreground">
                                    {errors.review_id}
                                </p>
                            )}
                            <Button type="submit" variant="outline" loading={processing} className="self-start">
                                Withdraw request
                            </Button>
                        </>
                    )}
                </Form>
            </>
        );
    }

    return (
        <>
            {review?.decision === 'rejected' && (
                <div
                    role="status"
                    className="flex flex-col gap-2 rounded-lg border border-warning/40 bg-warning/10 p-4"
                >
                    <p className="font-medium">Changes requested</p>
                    <p className="text-sm whitespace-pre-wrap">{review.reason}</p>
                </div>
            )}
            {ready ? (
                <Form action={`${baseUrl}/go-live`} method="post" className="flex flex-col gap-3">
                    {({ processing, errors }) => (
                        <>
                            <p className="text-sm text-muted-foreground">
                                Your required setup is complete. Submit it for review to open bookings and payments.
                            </p>
                            {errors.review_id && (
                                <p role="alert" className="text-sm text-destructive-foreground">
                                    {errors.review_id}
                                </p>
                            )}
                            <Button type="submit" loading={processing} className="self-start">
                                Request go-live
                            </Button>
                        </>
                    )}
                </Form>
            ) : (
                <Link href={baseUrl} className={buttonVariants({ variant: 'outline', className: 'self-start' })}>
                    Continue setup
                </Link>
            )}
        </>
    );
}
