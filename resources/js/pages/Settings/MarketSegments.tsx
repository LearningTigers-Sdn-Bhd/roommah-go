import { Button as BaseButton } from '@base-ui/react/button';
import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Segment = { id: number; name: string; active: boolean; in_use: boolean };

export default function MarketSegments({ segments, url }: { segments: Segment[]; url: string }) {
    const [editing, setEditing] = useState<Segment | 'new' | null>(null);
    const [archiving, setArchiving] = useState<Segment | null>(null);
    const segment = editing && editing !== 'new' ? editing : undefined;

    return (
        <AppLayout title="Market segments" actions={<Button onClick={() => setEditing('new')}>Add segment</Button>}>
            <Head title="Market segments" />
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Name</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead className="text-right">Actions</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {segments.map((row) => (
                        <TableRow key={row.id}>
                            <TableCell className="font-medium">{row.name}</TableCell>
                            <TableCell>
                                <Badge variant={row.active ? 'success' : 'secondary'}>
                                    {row.active ? 'Available' : 'Unavailable'}
                                </Badge>
                            </TableCell>
                            <TableCell>
                                <div className="flex justify-end gap-1">
                                    <Button size="sm" variant="ghost" onClick={() => setEditing(row)}>
                                        Edit
                                    </Button>
                                    {!row.in_use && (
                                        <Button size="sm" variant="ghost" onClick={() => setArchiving(row)}>
                                            Archive
                                        </Button>
                                    )}
                                </div>
                            </TableCell>
                        </TableRow>
                    ))}
                    {segments.length === 0 && (
                        <TableRow>
                            <TableCell colSpan={3}>No market segments yet.</TableCell>
                        </TableRow>
                    )}
                </TableBody>
            </Table>
            {editing && (
                <Dialog open onOpenChange={(open) => !open && setEditing(null)}>
                    <DialogPopup>
                        <DialogHeader>
                            <DialogTitle>{segment ? 'Edit market segment' : 'Add market segment'}</DialogTitle>
                        </DialogHeader>
                        <Form
                            action={segment ? `${url}/${segment.id}` : url}
                            method={segment ? 'put' : 'post'}
                            onSuccess={() => setEditing(null)}
                            transform={(data) => ({ ...data, active: data.active === 'on' })}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <DialogPanel className="grid gap-3">
                                        <div className="grid gap-1.5">
                                            <Label htmlFor="segment-name">Name</Label>
                                            <Input
                                                id="segment-name"
                                                name="name"
                                                defaultValue={segment?.name ?? ''}
                                                maxLength={50}
                                                required
                                            />
                                            {errors.name && (
                                                <p role="alert" className="text-sm text-destructive-foreground">
                                                    {errors.name}
                                                </p>
                                            )}
                                        </div>
                                        <Label className="flex items-center gap-2">
                                            <input
                                                type="checkbox"
                                                name="active"
                                                defaultChecked={segment?.active ?? true}
                                            />
                                            Available for new selections
                                        </Label>
                                    </DialogPanel>
                                    <DialogFooter>
                                        <Button variant="outline" onClick={() => setEditing(null)}>
                                            Cancel
                                        </Button>
                                        <Button
                                            type="submit"
                                            loading={processing}
                                            disabled={processing}
                                            render={<BaseButton focusableWhenDisabled />}
                                        >
                                            Save segment
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogPopup>
                </Dialog>
            )}
            {archiving && (
                <Dialog open onOpenChange={(open) => !open && setArchiving(null)}>
                    <DialogPopup>
                        <DialogHeader>
                            <DialogTitle>Archive {archiving.name}?</DialogTitle>
                        </DialogHeader>
                        <Form action={`${url}/${archiving.id}`} method="delete" onSuccess={() => setArchiving(null)}>
                            {({ errors, processing }) => (
                                <>
                                    {errors.name && (
                                        <DialogPanel>
                                            <p role="alert" className="text-sm text-destructive-foreground">
                                                {errors.name}
                                            </p>
                                        </DialogPanel>
                                    )}
                                    <DialogFooter>
                                        <Button variant="outline" onClick={() => setArchiving(null)}>
                                            Cancel
                                        </Button>
                                        <Button
                                            type="submit"
                                            variant="destructive"
                                            loading={processing}
                                            disabled={processing}
                                            render={<BaseButton focusableWhenDisabled />}
                                        >
                                            Archive segment
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogPopup>
                </Dialog>
            )}
        </AppLayout>
    );
}
