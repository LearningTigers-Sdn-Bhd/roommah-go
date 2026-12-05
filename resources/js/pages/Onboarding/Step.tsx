import { Form, Head, Link } from '@inertiajs/react';

import { StepProgress, type SetupProgress, type SetupStep } from '@/components/pms/onboarding/progress';
import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';
import type { BadgeData } from '@/types/pms';

type Props = {
    propertyName: string;
    status: BadgeData;
    progress: SetupProgress;
    step: SetupStep;
    isReview: boolean;
    baseUrl: string;
};

export default function Step({ propertyName, status, progress, step, isReview, baseUrl }: Props) {
    const propertyUrl = baseUrl.slice(0, -'/onboarding'.length);
    return (
        <AppLayout title="Property setup" actions={<StatusBadge badge={status} />}>
            <Head title={isReview ? 'Review property setup' : step.title} />
            <div className="grid gap-6 md:grid-cols-[16rem_minmax(0,1fr)]">
                <StepProgress progress={progress} baseUrl={baseUrl} current={isReview ? 'review' : step.key} />
                <Card>
                    <CardHeader>
                        <CardTitle>{isReview ? 'Review your setup' : step.title}</CardTitle>
                        <CardDescription>{isReview ? propertyName : step.description}</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        {isReview ? (
                            progress.percent === 100 ? (
                                <p>All required setup is complete.</p>
                            ) : (
                                <Link
                                    href={baseUrl}
                                    className={buttonVariants({ variant: 'outline', className: 'self-start' })}
                                >
                                    Continue setup
                                </Link>
                            )
                        ) : step.locked ? (
                            <p className="text-sm text-muted-foreground">
                                Complete the earlier steps to unlock this step.
                            </p>
                        ) : (
                            <>
                                {step.settings_path && (
                                    <Link
                                        href={propertyUrl + step.settings_path}
                                        className={buttonVariants({ variant: 'outline', className: 'self-start' })}
                                    >
                                        Open settings
                                    </Link>
                                )}
                                <Form action={`${baseUrl}/${step.key}`} method="post">
                                    {({ errors, processing }) => (
                                        <div className="flex flex-col gap-3">
                                            {!step.ready && step.required && (
                                                <p className="text-sm text-muted-foreground">
                                                    Save the required details in settings, then return here to continue.
                                                </p>
                                            )}
                                            {errors.intent && (
                                                <p role="alert" className="text-sm text-destructive-foreground">
                                                    {errors.intent}
                                                </p>
                                            )}
                                            <div className="flex flex-wrap gap-2">
                                                {step.ready && (
                                                    <Button
                                                        type="submit"
                                                        name="intent"
                                                        value="complete"
                                                        loading={processing}
                                                    >
                                                        Confirm and continue
                                                    </Button>
                                                )}
                                                {!step.required && (
                                                    <Button
                                                        type="submit"
                                                        name="intent"
                                                        value="skip"
                                                        variant="outline"
                                                        loading={processing}
                                                    >
                                                        Set up later
                                                    </Button>
                                                )}
                                            </div>
                                        </div>
                                    )}
                                </Form>
                            </>
                        )}
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
