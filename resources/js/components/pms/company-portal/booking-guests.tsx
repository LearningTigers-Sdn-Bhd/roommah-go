import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

export type BookingGuest = {
    id: number;
    stay_id: number;
    primary: boolean;
    name: string;
    email: string | null;
    phone: string | null;
    nationality_code: string | null;
    address_line1: string | null;
    city: string | null;
    country_code: string | null;
    date_of_birth: string | null;
};

const fields = [
    ['name', 'Name', 'text', 200],
    ['email', 'Email', 'email', 255],
    ['phone', 'Phone', 'tel', 40],
    ['nationality_code', 'Nationality (country code)', 'text', 2],
    ['date_of_birth', 'Date of birth', 'date', undefined],
    ['address_line1', 'Address', 'text', 200],
    ['city', 'City', 'text', 100],
    ['country_code', 'Country code', 'text', 2],
] as const;

export function BookingGuests({
    guests,
    editable,
    path,
    identityTypes,
}: {
    guests: BookingGuest[];
    editable: Record<string, boolean>;
    path: string;
    identityTypes: EnumOption[];
}) {
    return (
        <div className="flex flex-col gap-4">
            {(guests ?? []).map((guest) =>
                editable[guest.stay_id] ? (
                    <GuestForm
                        key={guest.id}
                        path={path}
                        stay={guest.stay_id}
                        guest={guest}
                        identityTypes={identityTypes}
                    />
                ) : (
                    <p key={guest.id} className="rounded-lg border bg-card p-4">
                        {guest.name}
                    </p>
                ),
            )}
            {(guests ?? [])
                .filter((guest) => guest.primary && editable[guest.stay_id])
                .map((guest) => (
                    <GuestForm
                        key={`add-${guest.stay_id}`}
                        path={path}
                        stay={guest.stay_id}
                        identityTypes={identityTypes}
                        heading={`Add a guest sharing with ${guest.name}`}
                    />
                ))}
        </div>
    );
}

function GuestForm({
    path,
    stay,
    guest,
    heading,
    identityTypes,
}: {
    path: string;
    stay: number;
    guest?: BookingGuest;
    heading?: string;
    identityTypes: EnumOption[];
}) {
    return (
        <Form
            method={guest ? 'put' : 'post'}
            action={guest ? `${path}/${guest.id}` : path}
            options={{ preserveScroll: true }}
            className="flex flex-col gap-3 rounded-lg border bg-card p-4"
        >
            {({ processing, errors }) => (
                <>
                    <h2 className="font-semibold">{heading ?? guest?.name}</h2>
                    <input type="hidden" name="stay_id" value={stay} />
                    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                        {fields.map(([name, label, type, maxLength]) => (
                            <label key={name} className="flex flex-col gap-1 text-sm">
                                {label}
                                <Input
                                    name={name}
                                    type={type}
                                    maxLength={maxLength}
                                    required={name === 'name'}
                                    defaultValue={guest?.[name] ?? ''}
                                />
                            </label>
                        ))}
                        <div className="flex flex-col gap-1 text-sm">
                            <span>ID document type</span>
                            <Select name="id_type" items={identityTypes}>
                                <SelectTrigger aria-label="ID document type">
                                    <SelectValue placeholder="Choose a type" />
                                </SelectTrigger>
                                <SelectPopup>
                                    {identityTypes.map((item) => (
                                        <SelectItem key={item.value} value={item.value}>
                                            {item.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                        </div>
                        <label className="flex flex-col gap-1 text-sm">
                            ID number
                            <Input name="id_number" maxLength={80} autoComplete="off" />
                        </label>
                    </div>
                    {Object.values(errors).map((error) => (
                        <p key={error} className="text-sm text-destructive" role="alert">
                            {error}
                        </p>
                    ))}
                    <Button type="submit" loading={processing} className="self-start">
                        {guest ? 'Save guest details' : 'Add guest'}
                    </Button>
                </>
            )}
        </Form>
    );
}
