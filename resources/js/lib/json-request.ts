export class JsonRequestError extends Error {
    constructor(
        message: string,
        readonly fields: Record<string, string>,
    ) {
        super(message);
    }
}

export async function jsonRequest<T>(
    url: string,
    method: 'POST' | 'PUT',
    body: unknown,
    headers?: Record<string, string>,
): Promise<T> {
    const token = document.cookie.split('; ').find((cookie) => cookie.startsWith('XSRF-TOKEN='));
    const response = await fetch(url, {
        method,
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            'X-XSRF-TOKEN': decodeURIComponent(token?.slice(11) ?? ''),
            ...headers,
        },
        body: JSON.stringify(body),
    });
    const data = await response.json().catch(() => null);
    if (!response.ok) {
        const fields = Object.fromEntries(
            Object.entries(data?.errors ?? {}).flatMap(([key, value]) => {
                const message = Array.isArray(value) ? value[0] : value;
                return typeof message === 'string' ? [[key, message]] : [];
            }),
        );
        const first = Object.values(fields)[0];
        throw new JsonRequestError(
            first ?? data?.message ?? data?.error?.message ?? 'The request could not be completed. Please try again.',
            fields,
        );
    }
    return data as T;
}
