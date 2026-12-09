export type Search = {
    arrival: string;
    departure: string;
    adults: number;
    children: number;
};

export type CancellationPolicy = {
    mode: 'free' | 'fixed' | 'percent';
    basis: 'stay' | 'first_night';
    steps: { days_before: number; value: string }[] | null;
};

export type BookingSelection = Pick<Search, 'adults' | 'children'> & {
    unit_type_id: number;
    rate_plan_id: number;
};

export type UnitPhoto = { id: number; url: string; alt_text: string; active: boolean; position: number };
export type UnitGallery = { unit_type_id: number; photos: UnitPhoto[]; amenities: string[] };

export type Offer = {
    unit_type_id: number;
    rate_plan_id: number;
    unit_type: string;
    rate_plan: string;
    currency: string;
    total: string;
    due_now: string;
    security_deposit?: string;
    tax_at_property: string;
    quote_version: string;
    cancellation_days: number;
    cancellation_percent: string;
    cancellation_policy?: CancellationPolicy;
    lines?: Offer[];
};

export type Hold = {
    hold: { status: 'held' | 'expired' | 'confirmed'; expires_at: string; quote_version: string };
    manage_url?: string;
    message?: string;
};

export type CheckoutOrder = {
    order_id: string;
    key_id: string;
    currency: string;
    amount_sen: number;
    callback_url?: string;
};

export class BookingError extends Error {
    constructor(
        message: string,
        readonly quote?: Offer,
    ) {
        super(message);
        this.name = 'BookingError';
    }
}

export async function bookingRequest<T>(url: string, method = 'GET', body?: unknown, idempotencyKey?: string) {
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (body !== undefined) headers['Content-Type'] = 'application/json';
    if (idempotencyKey) headers['Idempotency-Key'] = idempotencyKey;
    const response = await fetch(url, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (response.status === 204) return undefined as T;
    const data = await response.json().catch(() => null);
    if (!response.ok) {
        const detail = data?.error;
        const field = Object.values(data?.errors ?? {})
            .flat()
            .find((value): value is string => typeof value === 'string');
        throw new BookingError(
            detail?.message || field || data?.message || 'The booking service is unavailable. Please try again.',
            detail?.quote,
        );
    }
    return data as T;
}

export function bookingMoney(currency: string, amount: string) {
    const [whole, fraction = ''] = amount.split('.');
    return `${currency} ${whole}.${fraction.padEnd(2, '0')}`;
}

type RazorpayOptions = {
    key: string;
    order_id: string;
    amount: number;
    currency: string;
    name: string;
    handler?: () => void;
    callback_url?: string;
    redirect?: boolean;
    modal: { ondismiss: () => void };
};

type Checkout = new (options: RazorpayOptions) => { open(): void };

let checkoutLoader: Promise<Checkout> | undefined;

export function loadCheckout() {
    const host = window as Window & { Razorpay?: Checkout };
    if (host.Razorpay) return Promise.resolve(host.Razorpay);
    checkoutLoader ??= new Promise<Checkout>((resolve, reject) => {
        const script = document.createElement('script');
        script.src = 'https://checkout.razorpay.com/v1/checkout.js';
        script.async = true;
        const failure = () => {
            script.remove();
            checkoutLoader = undefined;
            reject(new BookingError('Curlec could not load. Please try again.'));
        };
        script.onload = () => (host.Razorpay ? resolve(host.Razorpay) : failure());
        script.onerror = failure;
        document.head.append(script);
    });
    return checkoutLoader;
}
