import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogPopup,
    DialogTitle,
} from '@/components/ui/dialog';

export type PortalCredential = { name: string; email: string; password: string };

export function CompanyPortalCredential({
    credential,
    onClose,
}: {
    credential: PortalCredential;
    onClose: () => void;
}) {
    const [copied, setCopied] = useState(false);
    const message = [
        'Sign in to the Roommah company portal.',
        `Sign-in page: ${window.location.origin}/login`,
        `Email: ${credential.email}`,
        `Temporary password: ${credential.password}`,
        'Change your password when you first sign in.',
    ].join('\n');

    return (
        <Dialog
            open
            onOpenChange={(open) => {
                if (!open) onClose();
            }}
        >
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Temporary portal password</DialogTitle>
                    <DialogDescription>
                        Copy the sign-in details now. A new password is required to share them again.
                    </DialogDescription>
                </DialogHeader>
                <dl className="flex flex-col gap-2 text-sm">
                    <div>
                        <dt className="text-muted-foreground">Email</dt>
                        <dd>{credential.email}</dd>
                    </div>
                    <div>
                        <dt className="text-muted-foreground">Temporary password</dt>
                        <dd className="font-mono break-all">{credential.password}</dd>
                    </div>
                </dl>
                <DialogFooter>
                    <Button variant="outline" onClick={onClose}>
                        Done
                    </Button>
                    <Button
                        onClick={async () => {
                            await navigator.clipboard.writeText(message);
                            setCopied(true);
                        }}
                    >
                        {copied ? 'Copied' : 'Copy sign-in details'}
                    </Button>
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}

export function CompanyPortalCredentials({
    credentials,
    onClose,
}: {
    credentials: PortalCredential[];
    onClose: () => void;
}) {
    const [copied, setCopied] = useState(false);
    const rows = [
        ['Company', 'Email', 'Temporary password', 'Sign-in URL'],
        ...credentials.map((c) => [c.name, c.email, c.password, window.location.origin + '/login']),
    ];

    function download() {
        const cell = (value: string) => {
            const text = /^[=+@\-\t\r\n]/.test(value) ? "'" + value : value;
            return '"' + text.replaceAll('"', '""') + '"';
        };
        const csv = rows.map((row) => row.map(cell).join(',')).join('\r\n');
        const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
        const a = document.createElement('a');
        a.href = url;
        a.download = 'roommah-company-portal-logins.csv';
        a.click();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
    }

    return (
        <Dialog
            open
            onOpenChange={(open) => {
                if (!open) onClose();
            }}
        >
            <DialogPopup>
                <DialogHeader>
                    <DialogTitle>Temporary portal passwords</DialogTitle>
                    <DialogDescription>
                        {credentials.length} new logins are ready. Copy or download the sign-in details now.
                    </DialogDescription>
                </DialogHeader>
                <DialogFooter>
                    <Button variant="outline" onClick={onClose}>
                        Done
                    </Button>
                    <Button
                        variant="outline"
                        onClick={async () => {
                            await navigator.clipboard.writeText(rows.map((row) => row.join('\t')).join('\n'));
                            setCopied(true);
                        }}
                    >
                        {copied ? 'Copied' : 'Copy details'}
                    </Button>
                    <Button onClick={download}>Download CSV</Button>
                </DialogFooter>
            </DialogPopup>
        </Dialog>
    );
}
