import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';

export function AdminBookingControls({
    code,
    enabled,
    mode,
}: {
    code: string;
    enabled: boolean;
    mode?: 'api' | 'microsite';
}) {
    const base = `/admin/properties/${code}`;
    return (
        <div className="grid gap-2">
            <Form action={`${base}/features/booking-engine`} method="put" transform={() => ({ active: !enabled })}>
                {({ processing }) => (
                    <Button type="submit" size="sm" variant="outline" loading={processing}>
                        {enabled ? 'Disable booking' : 'Enable booking'}
                    </Button>
                )}
            </Form>
            {enabled && mode && (
                <Form
                    action={`${base}/booking-engine-mode`}
                    method="put"
                    className="grid gap-2"
                    transform={() => ({ mode: mode === 'api' ? 'microsite' : 'api' })}
                >
                    {({ processing }) => (
                        <>
                            <Label className="flex items-center gap-2">
                                <input type="checkbox" required /> Take current booking site offline
                            </Label>
                            <div>
                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                    Switch to {mode === 'api' ? 'microsite' : 'API only'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </div>
    );
}
