import { Children, type ReactNode } from 'react';
import type { LucideIcon } from 'lucide-react';

import { FeatureSwitch } from '@/components/pms/admin/property/feature-switch';

export type Feature = { name: string; label: string; description: string; active: boolean };

// One module as a settings row. When it is on and has settings, they nest underneath on a connector line.
export function FeatureRow({
    feature,
    code,
    icon: Icon,
    children,
}: {
    feature: Feature;
    code: string;
    icon: LucideIcon;
    children?: ReactNode;
}) {
    const hasChildren = feature.active && Children.toArray(children).length > 0;
    return (
        <li className="px-4 py-4 sm:px-5">
            <div className="flex gap-3.5">
                <span
                    className={
                        'grid size-10 shrink-0 place-items-center rounded-lg ' +
                        (feature.active ? 'bg-primary/10 text-primary' : 'bg-muted text-muted-foreground')
                    }
                >
                    <Icon aria-hidden className="size-5" />
                </span>
                <FeatureSwitch
                    action={`/admin/properties/${code}/features/${feature.name}`}
                    field="active"
                    on={feature.active}
                    label={`${feature.active ? 'Disable' : 'Enable'} ${feature.label}`}
                >
                    <h2 className="flex items-center gap-2 font-medium">
                        {feature.label}
                        <span
                            className={
                                'rounded-full px-2 py-0.5 text-xs font-medium ' +
                                (feature.active ? 'bg-success/10 text-success' : 'bg-muted text-muted-foreground')
                            }
                        >
                            {feature.active ? 'On' : 'Off'}
                        </span>
                    </h2>
                    <p className="text-sm text-muted-foreground">{feature.description}</p>
                </FeatureSwitch>
            </div>
            {hasChildren && <div className="mt-4 ml-5 grid gap-5 border-l pl-6">{children}</div>}
        </li>
    );
}
