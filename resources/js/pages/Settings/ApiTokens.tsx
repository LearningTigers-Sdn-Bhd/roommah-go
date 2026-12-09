import { Head, Link, usePage } from '@inertiajs/react';

import { CreateTokenDialog, RevokeTokenDialog, type ApiAbility } from '@/components/pms/api-access/token-dialogs';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Token = {
    id: number;
    name: string;
    ability: string;
    created_at: string;
    expires_at: string | null;
    revoked_at: string | null;
};

type Props = { base: string; abilities: ApiAbility[]; tokens: Token[] | null; previous: string; next: string };

export default function ApiTokens({ base, abilities, tokens, previous, next }: Props) {
    const token = usePage().flash.apiToken;
    return (
        <AppLayout title="API tokens">
            <Head title="API tokens" />
            <div className="grid gap-4">
                <div className="flex justify-end">
                    <CreateTokenDialog base={base} abilities={abilities} />
                </div>
                {typeof token === 'string' && (
                    <Card role="status">
                        <CardContent className="grid gap-2">
                            <p>Copy this token now. It is shown once.</p>
                            <code className="break-all select-all">{token}</code>
                        </CardContent>
                    </Card>
                )}
                <Card>
                    {tokens?.length ? (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Name</TableHead>
                                    <TableHead>Ability</TableHead>
                                    <TableHead>Created</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead>
                                        <span className="sr-only">Actions</span>
                                    </TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {tokens.map((row) => (
                                    <TableRow key={row.id}>
                                        <TableCell>{row.name}</TableCell>
                                        <TableCell>
                                            {abilities.find(({ value }) => value === row.ability)?.label}
                                        </TableCell>
                                        <TableCell className="tabular-nums">{row.created_at.slice(0, 10)}</TableCell>
                                        <TableCell className="tabular-nums">
                                            {row.revoked_at
                                                ? 'Revoked'
                                                : row.expires_at
                                                  ? `Expires ${row.expires_at.slice(0, 10)}`
                                                  : 'Active'}
                                        </TableCell>
                                        <TableCell className="text-right">
                                            {!row.revoked_at && (
                                                <RevokeTokenDialog url={`${base}/${row.id}`} name={row.name} />
                                            )}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    ) : (
                        <CardContent className="text-sm text-muted-foreground">No API tokens on this page.</CardContent>
                    )}
                </Card>
                {(previous || next) && (
                    <nav aria-label="API token pages" className="flex gap-2">
                        {previous && (
                            <Link href={previous} className={buttonVariants({ variant: 'outline' })}>
                                Previous
                            </Link>
                        )}
                        {next && (
                            <Link href={next} className={buttonVariants({ variant: 'outline' })}>
                                Next
                            </Link>
                        )}
                    </nav>
                )}
            </div>
        </AppLayout>
    );
}
