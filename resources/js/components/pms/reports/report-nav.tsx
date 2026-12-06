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

function readXsrfToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export async function downloadReport(
    url: string,
    payload: Record<string, string | number | boolean>,
    fallbackName: string,
): Promise<void> {
    const xsrf = readXsrfToken();
    const res = await fetch(url, {
        method: 'POST',
        credentials: 'same-origin',
        headers: {
            'Content-Type': 'application/json',
            ...(xsrf ? { 'X-XSRF-TOKEN': xsrf } : {}),
        },
        body: JSON.stringify(payload),
    });
    if (!res.ok) {
        throw new Error('Could not export report.');
    }
    const blob = await res.blob();
    const disp = res.headers.get('Content-Disposition') ?? '';
    const nameMatch = disp.match(/filename="?([^"]+)"?/i);
    const filename = nameMatch ? nameMatch[1] : fallbackName;

    const href = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = href;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(href);
}
