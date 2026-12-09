import { useForm } from '@inertiajs/react';
import { FormErrors, numeric, SaveTransport, TransportInput, TransportSelect, TransportToggle } from './fields';
import type { CrewMember, Fare, Mode, Option, Vehicle } from '@/types/transport';

type SettingItem =
    | { kind: 'fares'; row?: Fare }
    | { kind: 'vehicles'; row?: Vehicle }
    | { kind: 'crew'; row?: CrewMember };

export function SettingEditor({
    item,
    url,
    modes,
    currency,
    close,
}: {
    item: SettingItem;
    url: string;
    modes: Option[];
    currency: string;
    close: () => void;
}) {
    const { kind, row } = item;
    const vehicle = item.kind === 'vehicles' ? item.row : undefined;
    const crew = item.kind === 'crew' ? item.row : undefined;
    const fare = item.kind === 'fares' ? item.row : undefined;
    const form = useForm({
        name: row?.name ?? '',
        active: row?.active ?? true,
        mode: vehicle?.mode ?? (modes[0]?.value as Mode),
        registration: vehicle?.registration ?? '',
        seats: vehicle?.seats ?? null,
        phone: crew?.phone ?? '',
        works_for: crew?.works_for ?? '',
        code: fare?.code ?? '',
        per_guest: fare?.charging_unit !== 'per_item',
        price: fare?.amount ?? '',
    });
    const { data, setData } = form;
    return (
        <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.transform(({ name, active, ...fields }) => ({
                    name,
                    active,
                    ...(kind === 'crew'
                        ? { phone: fields.phone, works_for: fields.works_for }
                        : kind === 'vehicles'
                          ? { mode: fields.mode, registration: fields.registration, seats: fields.seats }
                          : { code: fields.code, per_guest: fields.per_guest, price: fields.price }),
                }));
                form.submit(row ? 'put' : 'post', url, { preserveScroll: true, onSuccess: close });
            }}
        >
            <TransportInput
                label="Name"
                name="name"
                value={data.name}
                required
                maxLength={60}
                onChange={(event) => setData('name', event.target.value)}
            />
            {kind === 'vehicles' && (
                <>
                    <TransportSelect
                        label="Mode"
                        name="mode"
                        items={modes}
                        value={data.mode}
                        disabled={!!row}
                        change={(value) => setData('mode', value as Mode)}
                    />
                    <TransportInput
                        label="Registration"
                        name="registration"
                        value={data.registration}
                        maxLength={30}
                        onChange={(event) => setData('registration', event.target.value)}
                    />
                    <TransportInput
                        label="Seats"
                        name="seats"
                        type="number"
                        min={1}
                        max={9999}
                        value={data.seats ?? ''}
                        onChange={(event) => setData('seats', numeric(event.target.value))}
                    />
                </>
            )}
            {kind === 'crew' && (
                <>
                    <TransportInput
                        label="Phone"
                        name="phone"
                        type="tel"
                        value={data.phone}
                        maxLength={30}
                        onChange={(event) => setData('phone', event.target.value)}
                    />
                    <TransportInput
                        label="Works for"
                        name="works_for"
                        value={data.works_for}
                        maxLength={60}
                        onChange={(event) => setData('works_for', event.target.value)}
                    />
                </>
            )}
            {kind === 'fares' && (
                <>
                    <TransportInput
                        label="Code"
                        name="code"
                        value={data.code}
                        maxLength={20}
                        required
                        onChange={(event) => setData('code', event.target.value)}
                    />
                    <TransportSelect
                        label="Charged"
                        name="per_guest"
                        items={[
                            { value: 'guest', label: 'Per guest' },
                            { value: 'trip', label: 'Once per trip' },
                        ]}
                        value={data.per_guest ? 'guest' : 'trip'}
                        change={(value) => setData('per_guest', value === 'guest')}
                    />
                    <TransportInput
                        label={'Price (' + currency + ')'}
                        name="price"
                        type="number"
                        value={data.price}
                        min={0.01}
                        step={0.01}
                        required
                        onChange={(event) => setData('price', event.target.value)}
                    />
                </>
            )}
            {row && (
                <TransportToggle
                    label="Available"
                    name="active"
                    checked={data.active}
                    change={(value) => setData('active', value)}
                />
            )}
            <FormErrors errors={form.errors} />
            <div>
                <SaveTransport processing={form.processing} />
            </div>
        </form>
    );
}
