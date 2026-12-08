import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { BookingChildAges } from '@/components/pms/stays/booking-child-ages';
import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader, DialogPanel, DialogPopup, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export function ChangePackageParty({ url, adults, childAges }: { url: string; adults: number; childAges: number[] }) {
    const [open, setOpen] = useState(false);
    const [ages, setAges] = useState(childAges.map(String));
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <Button
                size="sm"
                variant="outline"
                onClick={() => {
                    setAges(childAges.map(String));
                    setOpen(true);
                }}
            >
                Change guests
            </Button>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Change guests</DialogTitle>
                </DialogHeader>
                <Form
                    action={url}
                    method="put"
                    transform={(data) => ({ ...data, child_ages: ages.map(Number) })}
                    onSuccess={() => setOpen(false)}
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-4">
                                <Label className="grid gap-1.5">
                                    Adults
                                    <Input name="adults" type="number" defaultValue={adults} min={1} required />
                                </Label>
                                {errors.adults && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.adults}
                                    </p>
                                )}
                                <BookingChildAges ages={ages} onChange={setAges} error={errors.child_ages} />
                            </DialogPanel>
                            <DialogFooter>
                                <Button type="submit" loading={processing} disabled={processing}>
                                    Save guests
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
