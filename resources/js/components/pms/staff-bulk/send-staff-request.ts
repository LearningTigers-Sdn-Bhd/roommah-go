export async function sendStaffRequest(url: string, payload: FormData | Record<string, unknown>) {
    const cookie = document.cookie.split('; ').find((item) => item.startsWith('XSRF-TOKEN='));
    const headers = { Accept: 'application/json', 'X-XSRF-TOKEN': decodeURIComponent(cookie?.slice(11) ?? '') };
    return await fetch(url, {
        method: 'POST',
        headers: payload instanceof FormData ? headers : { ...headers, 'Content-Type': 'application/json' },
        body: payload instanceof FormData ? payload : JSON.stringify(payload),
    });
}

export async function staffRequestError(response: Response) {
    const error: { message?: string; errors?: Record<string, string[]> } = await response.json().catch(() => ({}));
    return { errors: error.errors ?? {}, message: error.message ?? 'The request could not be completed.' };
}

export async function downloadStaffCredentials(response: Response, format: string) {
    const url = URL.createObjectURL(await response.blob());
    const download = document.createElement('a');
    download.href = url;
    download.download = `roommah-staff.${format}`;
    download.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
}
