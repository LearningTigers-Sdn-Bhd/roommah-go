import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

// A switch that saves on click. The form sends the opposite of the current value, plus any sibling values.
export function FeatureSwitch({
    action,
    field,
    on,
    label,
    data,
    errorKey,
    children,
}: {
    action: string;
    field: string;
    on: boolean;
    label: string;
    data?: Record<string, boolean>;
    errorKey?: string;
    children: ReactNode;
}) {
    return (
        <Form
            action={action}
            method="put"
            transform={() => ({ ...data, [field]: !on })}
            className="flex min-w-0 flex-1"
            options={{ preserveScroll: true }}
        >
            {({ processing, errors }) => (
                <div className="flex min-w-0 flex-1 items-start justify-between gap-4">
                    <div className="grid min-w-0 gap-1">
                        {children}
                        {errorKey && errors[errorKey] && (
                            <p role="alert" className="text-xs text-destructive">
                                {errors[errorKey]}
                            </p>
                        )}
                    </div>
                    <button
                        type="submit"
                        role="switch"
                        aria-checked={on}
                        aria-label={label}
                        disabled={processing}
                        className="relative mt-0.5 h-6 w-11 shrink-0 cursor-pointer rounded-full bg-input transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:opacity-60 aria-checked:bg-primary"
                    >
                        <span
                            aria-hidden
                            className="absolute top-0.5 left-0.5 size-5 rounded-full bg-white shadow-sm transition-transform in-aria-checked:translate-x-5"
                        />
                    </button>
                </div>
            )}
        </Form>
    );
}
