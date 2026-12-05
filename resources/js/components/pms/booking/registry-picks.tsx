import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

import { BookingFormErrors } from './staff-fields';

export type RegistryPick = {
    id: number;
    kind: 'property_amenity' | 'unit_amenity' | 'nearby';
    name: string;
    category: string;
    retired: boolean;
    active: boolean;
    display_name: string;
    description: string;
    position: number;
};

export function RegistryPicks({ entries, path, title }: { entries: RegistryPick[]; path: string; title: string }) {
    const [search, setSearch] = useState('');
    const filtered = entries.filter((entry) =>
        `${entry.name} ${entry.category}`.toLowerCase().includes(search.trim().toLowerCase()),
    );
    return (
        <Card>
            <CardHeader>
                <CardTitle>{title}</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-4">
                <Input
                    aria-label={`Search ${title.toLowerCase()}`}
                    placeholder="Search entries"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                />
                {filtered.length === 0 && <p className="text-sm text-muted-foreground">No matching entries.</p>}
                {filtered.map((entry) => (
                    <RegistryPickForm path={path} entry={entry} key={entry.id} />
                ))}
            </CardContent>
        </Card>
    );
}

function RegistryPickForm({ entry, path }: { entry: RegistryPick; path: string }) {
    const place = entry.kind === 'nearby';
    return (
        <Form
            action={`${path}/${entry.id}`}
            method="put"
            className="grid gap-3 rounded-lg border p-3"
            transform={(data) => ({
                ...data,
                active: data.active === 'on',
                position: Number(data.position ?? entry.position),
            })}
        >
            {({ errors, processing }) => (
                <>
                    <Label className="flex items-center gap-2">
                        <input type="checkbox" name="active" defaultChecked={entry.active} />
                        {entry.name}
                        {entry.retired ? ' · Retired' : entry.category ? ` · ${entry.category}` : ''}
                    </Label>
                    {place && (
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="grid gap-1">
                                <Label htmlFor={`place-name-${entry.id}`}>Name on your website</Label>
                                <Input
                                    id={`place-name-${entry.id}`}
                                    name="display_name"
                                    defaultValue={entry.display_name}
                                    maxLength={120}
                                />
                            </div>
                            <div className="grid gap-1">
                                <Label htmlFor={`place-description-${entry.id}`}>Description</Label>
                                <Input
                                    id={`place-description-${entry.id}`}
                                    name="description"
                                    defaultValue={entry.description}
                                    maxLength={500}
                                />
                            </div>
                            <div className="grid gap-1">
                                <Label htmlFor={`place-position-${entry.id}`}>Display order</Label>
                                <Input
                                    id={`place-position-${entry.id}`}
                                    name="position"
                                    type="number"
                                    min={0}
                                    max={9999}
                                    defaultValue={entry.position}
                                />
                            </div>
                        </div>
                    )}
                    <BookingFormErrors errors={errors} />
                    <div>
                        <Button type="submit" variant="outline" loading={processing}>
                            Save selection
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
