function readXsrfToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export async function downloadReport(
    url: string,
    payload: Record<string, string | number | boolean | number[]>,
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
