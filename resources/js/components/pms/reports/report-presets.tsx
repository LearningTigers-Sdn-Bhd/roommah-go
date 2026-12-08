import { Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

export type DatePreset = {
    key: string;
    label: string;
    from: string;
    to: string;
};

export function ReportPresets({
    presets,
    path,
    from,
    to,
}: {
    presets: DatePreset[];
    path: string;
    from: string;
    to: string;
}) {
    return (
        <nav aria-label="Quick dates" className="flex flex-wrap gap-2">
            {presets.map((preset) => {
                const active = preset.from === from && preset.to === to;
                const query = new URLSearchParams({ from: preset.from, to: preset.to }).toString();
                return (
                    <Link
                        key={preset.key}
                        href={`${path}?${query}`}
                        aria-current={active ? 'page' : undefined}
                        className={buttonVariants({ size: 'sm', variant: active ? 'secondary' : 'outline' })}
                    >
                        {preset.label}
                    </Link>
                );
            })}
        </nav>
    );
}
