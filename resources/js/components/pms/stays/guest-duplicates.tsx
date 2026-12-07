import { Form, Link } from '@inertiajs/react';

import { guestMatchLabel, type GuestMatch } from '@/components/pms/stays/booking-guest-fields';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

export function GuestDuplicates({
    guestId,
    matches,
    guestsUrl,
    canMerge,
}: {
    guestId: number;
    matches: GuestMatch[];
    guestsUrl: string;
    canMerge: boolean;
}) {
    if (matches.length === 0) return null;
    return (
        <Card>
            <CardHeader>
                <CardTitle>Possible duplicates</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-3">
                {matches.map((match) => (
                    <div
                        className="flex flex-wrap items-center justify-between gap-3 border-b pb-2 text-sm"
                        key={match.guest.id}
                    >
                        <div>
                            <Link className="font-medium underline" href={`${guestsUrl}/${match.guest.id}`}>
                                {match.guest.name}
                            </Link>
                            <p className="text-muted-foreground">{match.reasons.map(guestMatchLabel).join(', ')}</p>
                        </div>
                        {canMerge && (
                            <Form
                                action={`${guestsUrl}/${guestId}/merge`}
                                method="post"
                                onBefore={() =>
                                    window.confirm(
                                        `Merge ${match.guest.name} into this guest profile? This cannot be undone.`,
                                    )
                                }
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <input type="hidden" name="duplicate_id" value={match.guest.id} />
                                        <Button size="sm" variant="outline" loading={processing}>
                                            Merge profiles
                                        </Button>
                                        {errors.duplicate_id && (
                                            <p role="alert" className="text-destructive-foreground">
                                                {errors.duplicate_id}
                                            </p>
                                        )}
                                    </>
                                )}
                            </Form>
                        )}
                    </div>
                ))}
            </CardContent>
        </Card>
    );
}
