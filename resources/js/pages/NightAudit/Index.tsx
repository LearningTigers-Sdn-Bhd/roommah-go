import { useForm } from '@inertiajs/react';

import { AppLayout } from '@/layouts/app-layout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

type AuditHistoryRow = {
    id: number;
    date: string;
    trigger: string;
    status: string;
    forced: boolean;
    forceReason: string;
    exceptionCount: number;
};

type Props = {
    businessDate: string;
    canForce: boolean;
    audits: AuditHistoryRow[];
    urls: { run: string };
};

export default function NightAuditIndex({ businessDate, canForce, audits, urls }: Props) {
    const form = useForm({
        forced: false,
        force_reason: '',
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.post(urls.run);
    }

    return (
        <AppLayout title="Night Audit">
            <div className="space-y-6">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Night audit</h1>
                    <p className="text-sm text-muted-foreground">
                        Current business date: <span className="font-medium text-foreground">{businessDate}</span>
                    </p>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle className="text-base">Run night audit</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={submit} className="space-y-4">
                            {canForce && (
                                <div className="space-y-2">
                                    <label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            checked={form.data.forced}
                                            onChange={(e) => form.setData('forced', e.target.checked)}
                                        />
                                        Force close with reason
                                    </label>
                                    {form.data.forced && (
                                        <div className="space-y-1">
                                            <Label htmlFor="force_reason">Force reason</Label>
                                            <Input
                                                id="force_reason"
                                                value={form.data.force_reason}
                                                onChange={(e) => form.setData('force_reason', e.target.value)}
                                            />
                                        </div>
                                    )}
                                </div>
                            )}
                            <Button type="submit" disabled={form.processing}>
                                Run night audit for {businessDate}
                            </Button>
                        </form>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle className="text-base">Recent audit runs</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Business date</TableHead>
                                    <TableHead>Trigger</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead>Forced</TableHead>
                                    <TableHead className="text-right">Exceptions</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {audits.map((row) => (
                                    <TableRow key={row.id}>
                                        <TableCell>{row.date}</TableCell>
                                        <TableCell>{row.trigger}</TableCell>
                                        <TableCell>{row.status}</TableCell>
                                        <TableCell>{row.forced ? row.forceReason : 'No'}</TableCell>
                                        <TableCell className="text-right">{row.exceptionCount}</TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
