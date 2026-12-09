import { useForm } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { FormErrors } from './fields';

type ActionData = Record<string, string | number | boolean | null>;

export function TransportAction({
    url,
    method,
    payload = {},
    label,
    confirm,
    disabled,
}: {
    url: string;
    method: 'put' | 'post' | 'delete';
    payload?: ActionData;
    label: string;
    confirm?: string;
    disabled?: boolean;
}) {
    const form = useForm<ActionData>({});
    return (
        <div className="flex flex-col items-start gap-1">
            <Button
                type="button"
                variant="outline"
                size="sm"
                loading={form.processing}
                disabled={disabled || form.processing}
                onClick={() => {
                    if (!confirm || window.confirm(confirm)) {
                        form.transform(() => payload);
                        form.submit(method, url, { preserveScroll: true });
                    }
                }}
            >
                {label}
            </Button>
            <FormErrors errors={form.errors} />
        </div>
    );
}
