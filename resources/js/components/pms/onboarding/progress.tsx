import { Link } from '@inertiajs/react';

import { cn } from '@/lib/utils';

export type SetupStep = {
    key: string;
    title: string;
    description: string;
    settings_path?: string;
    required: boolean;
    ready: boolean;
    complete: boolean;
    skipped: boolean;
    locked: boolean;
};

export type SetupProgress = {
    steps: SetupStep[];
    percent: number;
    next: string;
};

export function StepProgress({
    progress,
    baseUrl,
    current,
}: {
    progress: SetupProgress;
    baseUrl: string;
    current: string;
}) {
    return (
        <nav aria-label="Property setup progress" className="flex min-w-0 flex-col gap-3">
            <div className="flex flex-col gap-2 px-3">
                <p className="text-sm font-medium tabular-nums">{progress.percent}% of required setup complete</p>
                <progress
                    aria-label="Required setup complete"
                    className="h-2 w-full overflow-hidden rounded-full bg-muted [&::-webkit-progress-bar]:bg-muted [&::-webkit-progress-value]:bg-primary [&::-moz-progress-bar]:bg-primary"
                    value={progress.percent}
                    max={100}
                />
            </div>
            <ol className="flex flex-col gap-1">
                {progress.steps.map((step) => {
                    const summary = (
                        <>
                            <span className="font-medium">{step.title}</span>
                            <span className="text-xs text-muted-foreground">
                                {step.locked
                                    ? 'Locked'
                                    : step.complete
                                      ? 'Complete'
                                      : step.skipped
                                        ? 'Skipped'
                                        : step.required
                                          ? 'Required'
                                          : 'Optional'}
                            </span>
                        </>
                    );
                    return (
                        <li key={step.key} className="text-sm">
                            {step.locked ? (
                                <span className="flex justify-between gap-2 px-3 py-2 text-muted-foreground">
                                    {summary}
                                </span>
                            ) : (
                                <Link
                                    href={`${baseUrl}/${step.key}`}
                                    aria-current={step.key === current ? 'step' : undefined}
                                    className={cn(
                                        'flex justify-between gap-2 rounded-md px-3 py-2 hover:bg-muted',
                                        step.key === current && 'bg-muted',
                                    )}
                                >
                                    {summary}
                                </Link>
                            )}
                        </li>
                    );
                })}
                <li>
                    <Link
                        href={`${baseUrl}/review`}
                        aria-current={current === 'review' ? 'step' : undefined}
                        className={cn(
                            'block rounded-md px-3 py-2 text-sm font-medium hover:bg-muted',
                            current === 'review' && 'bg-muted',
                        )}
                    >
                        Review
                    </Link>
                </li>
            </ol>
        </nav>
    );
}
