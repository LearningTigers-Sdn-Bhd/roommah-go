import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';

// The app's empty state: an icon on soft rings, what is missing, what to do about it, and an optional action.
export function EmptyState({
    icon: Icon,
    title,
    description,
    children,
    bare,
    compact,
}: {
    icon: LucideIcon;
    title: string;
    description: string;
    children?: ReactNode;
    bare?: boolean;
    compact?: boolean;
}) {
    return (
        <div
            className={
                'grid justify-items-center gap-1.5 px-6 text-center ' +
                (compact ? 'py-8 ' : 'py-14 ') +
                (bare ? '' : 'rounded-xl border border-dashed bg-muted/20')
            }
        >
            {compact ? (
                <span className="mb-2 grid size-12 place-items-center rounded-full bg-primary/10 ring-1 ring-primary/15">
                    <Icon aria-hidden className="size-6 text-primary" />
                </span>
            ) : (
                <span className="mb-3 grid size-20 place-items-center rounded-full bg-primary/5 ring-1 ring-primary/10">
                    <span className="grid size-14 place-items-center rounded-full bg-primary/10 ring-1 ring-primary/15">
                        <Icon aria-hidden className="size-7 text-primary" />
                    </span>
                </span>
            )}
            <h3 className="text-base font-semibold">{title}</h3>
            <p className="max-w-md text-sm text-muted-foreground">{description}</p>
            {children && <div className="mt-4 flex flex-wrap justify-center gap-2">{children}</div>}
        </div>
    );
}
