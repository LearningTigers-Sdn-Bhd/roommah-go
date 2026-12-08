import { Form, router } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import { CompanyLayout } from '@/components/pms/city-ledger/company-layout';
import { CompanyPortalCredential, type PortalCredential } from '@/components/pms/city-ledger/company-portal-credential';
import type { CompanyDetail, CompanyUrls } from '@/components/pms/city-ledger/types';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { jsonRequest } from '@/lib/json-request';

type Login = { email: string; status: string; pending: boolean; canReset: boolean; lastSentAt: string | null };
type PortalResult = { credential?: PortalCredential; url: string };

export default function Portal({
    company,
    urls,
    canManage,
    cutoff,
    login,
}: {
    company: CompanyDetail;
    urls: CompanyUrls;
    canManage: boolean;
    cutoff: number | null;
    login: Login | null;
}) {
    const [credential, setCredential] = useState<PortalCredential | null>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');

    async function request(url: string, method: 'PUT' | 'POST', input: unknown) {
        setBusy(true);
        setError('');
        try {
            const result = await jsonRequest<PortalResult>(url, method, input);
            if (result.credential) setCredential(result.credential);
            else router.reload();
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'The portal login could not be updated.');
        } finally {
            setBusy(false);
        }
    }

    function save(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const fields = new FormData(event.currentTarget);
        const days = fields.get('portal_cancel_cutoff_days');
        void request(urls.portal, 'PUT', {
            portal_email: fields.get('portal_email'),
            portal_cancel_cutoff_days: days === '' ? null : Number(days),
        });
    }

    return (
        <CompanyLayout tab="portal" company={company} canManage={canManage} urls={urls}>
            <section className="flex max-w-xl flex-col gap-4 rounded-lg border bg-card p-4">
                <div>
                    <h2 className="font-semibold">Portal login</h2>
                    <p className="text-sm text-muted-foreground">{login?.status ?? 'No login configured'}</p>
                </div>
                <form onSubmit={save} className="flex flex-col gap-3">
                    <label className="flex flex-col gap-1 text-sm">
                        Portal login email
                        <Input
                            key={login?.email}
                            name="portal_email"
                            type="email"
                            defaultValue={login?.email ?? ''}
                            disabled={!canManage || busy}
                        />
                    </label>
                    <label className="flex flex-col gap-1 text-sm">
                        Free cancellation days before arrival
                        <Input
                            key={cutoff}
                            name="portal_cancel_cutoff_days"
                            type="number"
                            min={0}
                            defaultValue={cutoff ?? ''}
                            disabled={!canManage || busy}
                        />
                        <span className="text-muted-foreground">Leave blank to require cancellation requests.</span>
                    </label>
                    {canManage && (
                        <Button type="submit" loading={busy} className="self-start">
                            Save portal settings
                        </Button>
                    )}
                </form>
                {error && (
                    <p role="alert" className="text-sm text-destructive">
                        {error}
                    </p>
                )}
                {canManage && login?.pending && (
                    <Form action={urls.portal + '/resend'} method="post">
                        {({ processing, errors }) => (
                            <>
                                <Button type="submit" variant="outline" loading={processing}>
                                    Resend invitation
                                </Button>
                                {errors.portal_email && (
                                    <p role="alert" className="text-sm text-destructive">
                                        {errors.portal_email}
                                    </p>
                                )}
                            </>
                        )}
                    </Form>
                )}
                {canManage && login?.canReset && (
                    <Button
                        variant="outline"
                        className="self-start"
                        disabled={busy}
                        onClick={() => void request(urls.portal + '/reset', 'POST', {})}
                    >
                        Reset temporary password
                    </Button>
                )}
            </section>
            {credential && (
                <CompanyPortalCredential
                    credential={credential}
                    onClose={() => {
                        setCredential(null);
                        router.reload();
                    }}
                />
            )}
        </CompanyLayout>
    );
}
