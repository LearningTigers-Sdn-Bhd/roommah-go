import { Head } from '@inertiajs/react';
import { useState } from 'react';

import {
    RegistryCategoryForm,
    RegistryEntryForm,
    type RegistryCategory,
    type RegistryEntry,
} from '@/components/pms/booking/registry-admin-forms';
import type { Choice } from '@/components/pms/booking/staff-fields';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { AppLayout } from '@/layouts/app-layout';

type Props = { entries: RegistryEntry[]; categories: RegistryCategory[]; kinds: Choice[]; statuses: Choice[] };

export default function BookingRegistry({ entries, categories, kinds, statuses }: Props) {
    const [search, setSearch] = useState('');
    const filtered = entries.filter((entry) =>
        `${entry.name} ${entry.status}`.toLowerCase().includes(search.trim().toLowerCase()),
    );
    const amenityKinds = kinds.filter((kind) => kind.value !== 'nearby');
    return (
        <AppLayout title="Booking registry">
            <Head title="Booking registry" />
            <div className="grid items-start gap-6 lg:grid-cols-2">
                <Card>
                    <CardHeader>
                        <CardTitle>Amenities and places</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-4">
                        <RegistryEntryForm kinds={kinds} categories={categories} statuses={statuses} />
                        <Input
                            aria-label="Search registry entries"
                            placeholder="Search by name or status"
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                        />
                        {filtered.map((entry) => (
                            <RegistryEntryForm
                                entry={entry}
                                kinds={kinds}
                                categories={categories}
                                statuses={statuses}
                                key={entry.id}
                            />
                        ))}
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>Amenity categories</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-4">
                        <RegistryCategoryForm kinds={amenityKinds} />
                        {categories.map((category) => (
                            <RegistryCategoryForm category={category} kinds={amenityKinds} key={category.id} />
                        ))}
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
