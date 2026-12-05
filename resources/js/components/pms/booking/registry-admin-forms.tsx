import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

import { BookingChoice, BookingFormErrors, BookingSettingField, type Choice } from './staff-fields';

export type RegistryCategory = { id: number; kind: string; name: string; position: number };
export type RegistryEntry = {
    id: number;
    kind: string;
    category_id: number | null;
    name: string;
    url: string;
    status: string;
    position: number;
    proposed_by_property_id: number | null;
};

export function RegistryCategoryForm({ category, kinds }: { category?: RegistryCategory; kinds: Choice[] }) {
    const url = '/admin/booking-registry/categories';
    const id = `category-kind-${category?.id ?? 'new'}`;
    return (
        <Form
            action={category ? `${url}/${category.id}` : url}
            method={category ? 'put' : 'post'}
            className="grid gap-3 rounded-lg border p-3"
            transform={(data) => ({
                kind: category?.kind ?? data.kind,
                name: data[`${id}-name`],
                position: Number(data[`${id}-position`]),
            })}
        >
            {({ errors, processing }) => (
                <>
                    {category ? (
                        <p className="font-medium">{category.name}</p>
                    ) : (
                        <BookingChoice
                            id={id}
                            name="kind"
                            label="Amenity type"
                            value={kinds[0]?.value}
                            choices={kinds}
                        />
                    )}
                    <BookingSettingField
                        name={`${id}-name`}
                        label="Category name"
                        value={category?.name}
                        maxLength={120}
                    />
                    <BookingSettingField
                        name={`${id}-position`}
                        label="Display order"
                        type="number"
                        min={0}
                        max={9999}
                        value={category?.position ?? 0}
                    />
                    <BookingFormErrors errors={errors} />
                    <div>
                        <Button type="submit" variant="outline" loading={processing}>
                            {category ? 'Save category' : 'Add category'}
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}

export function RegistryEntryForm({
    entry,
    kinds,
    categories,
    statuses,
}: {
    entry?: RegistryEntry;
    kinds: Choice[];
    categories: RegistryCategory[];
    statuses: Choice[];
}) {
    const [kind, setKind] = useState(entry?.kind ?? kinds[0]?.value);
    const id = `registry-entry-${entry?.id ?? 'new'}`;
    const url = '/admin/booking-registry/entries';
    const isPlace = kind === 'nearby';
    const allowedStatuses = statuses.filter((status) =>
        isPlace ? status.value !== 'retired' : ['approved', 'retired'].includes(status.value),
    );
    const allowedCategories = categories
        .filter((category) => category.kind === kind)
        .map((category) => ({ value: String(category.id), label: category.name }));
    return (
        <Form
            action={entry ? `${url}/${entry.id}` : url}
            method={entry ? 'put' : 'post'}
            className="grid gap-3 rounded-lg border p-3"
            transform={(data) => ({
                kind,
                name: data[`${id}-name`],
                status: data.status,
                url: isPlace ? data[`${id}-url`] : '',
                position: Number(data[`${id}-position`]),
                category_id: isPlace || !data.category_id ? null : Number(data.category_id),
            })}
        >
            {({ errors, processing }) => (
                <>
                    {entry ? (
                        <p className="font-medium">
                            {entry.name}
                            {entry.proposed_by_property_id ? ' · Property suggestion' : ''}
                        </p>
                    ) : (
                        <div className="grid gap-1">
                            <Label htmlFor={`${id}-kind`}>Entry type</Label>
                            <Select
                                items={kinds}
                                name="kind"
                                value={kind}
                                onValueChange={(value) => value && setKind(value)}
                            >
                                <SelectTrigger id={`${id}-kind`}>
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectPopup>
                                    {kinds.map((type) => (
                                        <SelectItem key={type.value} value={type.value}>
                                            {type.label}
                                        </SelectItem>
                                    ))}
                                </SelectPopup>
                            </Select>
                        </div>
                    )}
                    <BookingSettingField name={`${id}-name`} label="Name" value={entry?.name} maxLength={120} />
                    {isPlace ? (
                        <BookingSettingField
                            name={`${id}-url`}
                            label="HTTPS link"
                            type="url"
                            value={entry?.url}
                            maxLength={2048}
                        />
                    ) : (
                        <BookingChoice
                            key={kind}
                            id={`${id}-category`}
                            name="category_id"
                            label="Category"
                            value={entry?.category_id ? String(entry.category_id) : allowedCategories[0]?.value}
                            choices={allowedCategories}
                        />
                    )}
                    <BookingChoice
                        key={`${kind}-status`}
                        id={`${id}-status`}
                        name="status"
                        label="Status"
                        value={entry?.status ?? 'approved'}
                        choices={allowedStatuses}
                    />
                    <BookingSettingField
                        name={`${id}-position`}
                        label="Display order"
                        type="number"
                        min={0}
                        max={9999}
                        value={entry?.position ?? 0}
                    />
                    <BookingFormErrors errors={errors} />
                    <div>
                        <Button type="submit" variant="outline" loading={processing}>
                            {entry ? 'Save registry entry' : 'Add registry entry'}
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
