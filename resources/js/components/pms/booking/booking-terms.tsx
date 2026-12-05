import { bookingMoney, type Offer } from './booking-api';

export function BookingTerms({ offer }: { offer: Offer }) {
    const policy = offer.cancellation_policy;
    if (!policy) {
        const free = /^0(?:\.0+)?$/.test(offer.cancellation_percent) || offer.cancellation_days === 0;
        return (
            <p className="text-sm text-muted-foreground">
                {free
                    ? 'Free online cancellation before check-in day.'
                    : `Free cancellation with at least ${offer.cancellation_days} days' notice. Later cancellations before check-in day incur a ${offer.cancellation_percent}% fee on the room price plus applicable tax.`}
            </p>
        );
    }
    if (policy.mode === 'free')
        return <p className="text-sm text-muted-foreground">Free online cancellation before check-in day.</p>;
    return (
        <div className="grid gap-2 text-sm text-muted-foreground">
            <p>Cancellation fees per unit before applicable tax</p>
            <ul className="grid gap-1">
                {policy.steps?.map((step) => (
                    <li key={step.days_before} className="flex justify-between gap-3">
                        <span>{step.days_before} or more days’ notice</span>
                        <span>
                            {/^(0|0\.0+)$/.test(step.value)
                                ? 'Free'
                                : policy.mode === 'fixed'
                                  ? bookingMoney(offer.currency, step.value)
                                  : `${step.value}% of ${policy.basis === 'first_night' ? 'the first night' : 'the room price'}`}
                        </span>
                    </li>
                ))}
            </ul>
            <p>The final fee applies when you give less notice. Online cancellation closes on check-in day.</p>
        </div>
    );
}
