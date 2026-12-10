import { DashboardCardHeader } from '@/components/pms/admin/dashboard-card-header';
import { Card, CardContent } from '@/components/ui/card';

type Month = { month: string; signups: number; live: number };

export function PropertyGrowth({ months }: { months?: Month[] }) {
    const max = Math.max(1, ...(months ?? []).flatMap((row) => [row.signups, row.live]));
    return (
        <Card className="min-w-0 rounded-xl">
            <DashboardCardHeader
                title="Property growth"
                description="Sign-ups and go-lives over the last six months"
                href="/admin/onboarding"
                linkLabel="Onboarding"
            />
            <CardContent className="px-4 pb-4 sm:px-5 sm:pb-5">
                {!months ? (
                    <p role="status">Loading growth…</p>
                ) : !months.length ? (
                    <p>No growth data yet.</p>
                ) : (
                    <>
                        <div className="mb-5 flex gap-5 text-xs text-muted-foreground">
                            <span className="flex items-center gap-2">
                                <i className="size-2 rounded-full bg-primary" />
                                Sign-ups
                            </span>
                            <span className="flex items-center gap-2">
                                <i className="size-2 rounded-full bg-muted-foreground/30" />
                                Go-lives
                            </span>
                        </div>
                        <div className="relative isolate flex justify-around gap-1">
                            <div
                                aria-hidden
                                className="absolute inset-x-0 top-0 bottom-6 -z-10 flex flex-col justify-between"
                            >
                                {[0, 1, 2, 3].map((line) => (
                                    <div key={line} className="border-t border-dashed" />
                                ))}
                            </div>
                            {months.map((row) => {
                                const date = new Date(row.month + '-01T00:00:00Z');
                                const month = date.toLocaleDateString('en-MY', { month: 'short', timeZone: 'UTC' });
                                return (
                                    <div
                                        key={row.month}
                                        className="min-w-0 flex-1"
                                        role="img"
                                        aria-label={
                                            row.month + ', ' + row.signups + ' sign-ups, ' + row.live + ' go-lives'
                                        }
                                    >
                                        <div
                                            aria-hidden
                                            className="flex h-32 sm:h-40 items-end justify-center gap-1 pt-5"
                                        >
                                            {[row.signups, row.live].map((value, index) => (
                                                <div
                                                    key={index}
                                                    className={
                                                        'relative w-1/3 max-w-6 rounded-md ' +
                                                        (index === 0 ? 'bg-primary' : 'bg-muted-foreground/30')
                                                    }
                                                    style={{ height: (100 * value) / max + '%' }}
                                                >
                                                    {value > 0 && (
                                                        <span className="absolute inset-x-0 bottom-full mb-1 text-center text-xs font-medium tabular-nums">
                                                            {value}
                                                        </span>
                                                    )}
                                                </div>
                                            ))}
                                        </div>
                                        <div className="mt-2 text-center text-xs text-muted-foreground">{month}</div>
                                    </div>
                                );
                            })}
                        </div>
                    </>
                )}
            </CardContent>
        </Card>
    );
}
