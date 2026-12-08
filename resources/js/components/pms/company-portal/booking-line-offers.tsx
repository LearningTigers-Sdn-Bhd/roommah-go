import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type Offer = { unit_type_id: number; name: string; total: string; available: number; reason?: string };

export function BookingLineOffers({
    offers,
    currency,
    selected,
    onSelect,
}: {
    offers: Offer[];
    currency: string;
    selected: number | null;
    onSelect: (id: number | null) => void;
}) {
    const choices = offers
        .filter((offer) => !offer.reason)
        .map((offer) => ({ value: offer.unit_type_id, label: `${offer.name} · ${currency} ${offer.total}` }));
    if (!choices.length) return null;
    return (
        <div className="flex flex-col gap-1 text-sm">
            <span id="portal-unit-type">Unit type</span>
            <Select name="unit_type_id" items={choices} value={selected} onValueChange={onSelect}>
                <SelectTrigger aria-labelledby="portal-unit-type">
                    <SelectValue placeholder="Choose a unit type" />
                </SelectTrigger>
                <SelectPopup>
                    {choices.map((item) => (
                        <SelectItem key={item.value} value={item.value}>
                            {item.label}
                        </SelectItem>
                    ))}
                </SelectPopup>
            </Select>
        </div>
    );
}
