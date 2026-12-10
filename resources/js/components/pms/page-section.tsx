import type { ReactNode } from 'react';

// A titled block of a page without a card around it: heading, one line of help, then the content.
export function PageSection({
    title,
    note,
    action,
    children,
}: {
    title: string;
    note?: string;
    action?: ReactNode;
    children: ReactNode;
}) {
    return (
        <section aria-label={title} className="grid gap-3">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h2 className="font-semibold">{title}</h2>
                    {note && <p className="text-sm text-muted-foreground">{note}</p>}
                </div>
                {action}
            </div>
            {children}
        </section>
    );
}
