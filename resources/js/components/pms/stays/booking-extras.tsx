import type { AddOnOption } from '@/components/pms/stays/stay-add-ons';

export function BookingExtras({
    options,
    chosen,
    declined,
    onChange,
}: {
    options: AddOnOption[];
    chosen: number[];
    declined: number[];
    onChange: (chosen: number[], declined: number[]) => void;
}) {
    const priced = options.filter((item) => item.default_amount !== null);
    if (priced.length === 0) return null;

    return (
        <fieldset className="grid gap-2">
            <legend className="mb-2 text-sm font-medium">Add-ons</legend>
            {priced.map((item) => {
                const selected = item.auto_add ? !declined.includes(item.id) : chosen.includes(item.id);
                return (
                    <label className="flex items-center gap-2 text-sm" key={item.id}>
                        <input
                            type="checkbox"
                            checked={selected}
                            onChange={(e) => {
                                if (item.auto_add) {
                                    onChange(
                                        chosen,
                                        e.target.checked
                                            ? declined.filter((id) => id !== item.id)
                                            : [...declined, item.id],
                                    );
                                } else {
                                    onChange(
                                        e.target.checked ? [...chosen, item.id] : chosen.filter((id) => id !== item.id),
                                        declined,
                                    );
                                }
                            }}
                        />
                        <span>
                            {item.name} · {item.default_amount}
                            {item.auto_add ? ' · Added automatically' : ''}
                        </span>
                    </label>
                );
            })}
        </fieldset>
    );
}
