import { Button as BaseButton } from '@base-ui/react/button';
import { Form } from '@inertiajs/react';
import { PencilIcon } from 'lucide-react';
import { useState } from 'react';

import { TransactionCodeHistory, type CodeVersion } from '@/components/pms/transaction-code-history';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogFooter,
    DialogHeader,
    DialogPanel,
    DialogPopup,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export function CatalogueCode({
    code,
    name,
    url,
    history,
}: {
    code: string;
    name: string;
    url: string;
    history: CodeVersion[];
}) {
    const [open, setOpen] = useState(false);
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <div className="flex items-center gap-1">
                <span className="font-mono text-xs">{code}</span>
                <DialogTrigger aria-label={`Edit code for ${name}`} render={<Button size="icon-xs" variant="ghost" />}>
                    <PencilIcon />
                </DialogTrigger>
            </div>
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Edit code for {name}</DialogTitle>
                </DialogHeader>
                <Form action={url} method="put" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            <DialogPanel className="grid gap-2">
                                <Label htmlFor="catalogue-code">Code</Label>
                                <Input id="catalogue-code" name="code" defaultValue={code} maxLength={20} required />
                                {errors.code && (
                                    <p role="alert" className="text-sm text-destructive-foreground">
                                        {errors.code}
                                    </p>
                                )}
                                <TransactionCodeHistory history={history} />
                            </DialogPanel>
                            <DialogFooter>
                                <Button variant="outline" onClick={() => setOpen(false)}>
                                    Cancel
                                </Button>
                                <Button
                                    type="submit"
                                    loading={processing}
                                    disabled={processing}
                                    render={<BaseButton focusableWhenDisabled />}
                                >
                                    Save code
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogPopup>
        </Dialog>
    );
}
