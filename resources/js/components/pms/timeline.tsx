import type { ReactNode } from 'react';

export type TimelineItem = { title: string; note?: string; at: ReactNode; key?: string };

// A vertical list of dated events joined by a line.
export function Timeline({ items }: { items: TimelineItem[] }) {
    return (
        <ol className="ml-1.5 grid gap-5 border-l pl-6">
            {items.map((item, index) => (
                <li key={item.key ?? index} className="relative flex items-start justify-between gap-3">
                    <span
                        aria-hidden
                        className="absolute top-1.5 -left-[29px] size-2.5 rounded-full bg-primary ring-4 ring-card"
                    />
                    <span className="grid gap-0.5 text-sm">
                        <span className="font-medium">{item.title}</span>
                        {item.note && <span className="text-xs text-muted-foreground">{item.note}</span>}
                    </span>
                    <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{item.at}</span>
                </li>
            ))}
        </ol>
    );
}
