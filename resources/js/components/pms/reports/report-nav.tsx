import { Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

type Props = {
    baseUrl: string;
    active: 'police' | 'non-national-guests' | 'tourism-tax';
};

export function ReportNav({ baseUrl, active }: Props) {
    const items: Array<{ key: Props['active']; label: string; href: string }> = [
        { key: 'police', label: 'Police / guest register', href: `${baseUrl}/police` },
        { key: 'non-national-guests', label: 'Non-national guests', href: `${baseUrl}/non-national-guests` },
        { key: 'tourism-tax', label: 'Tourism tax', href: `${baseUrl}/tourism-tax` },
    ];

    return (
        <nav aria-label="Legal reports" className="flex flex-wrap items-center gap-2">
            <Link href={baseUrl} className={buttonVariants({ size: 'sm', variant: 'ghost' })}>
                All reports
            </Link>
            {items.map((item) => (
                <Link
                    key={item.key}
                    href={item.href}
                    className={buttonVariants({
                        size: 'sm',
                        variant: active === item.key ? 'default' : 'outline',
                    })}
                >
                    {item.label}
                </Link>
            ))}
        </nav>
    );
}

export { downloadReport } from '@/lib/report-download';
