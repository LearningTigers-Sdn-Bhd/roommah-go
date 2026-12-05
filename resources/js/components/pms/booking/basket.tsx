import type { FormEvent } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

import { bookingMoney, type BookingSelection, type Offer, type UnitGallery } from './booking-api';

export type BasketItem = { key: string; offer: Offer; selection: BookingSelection };

export function BookingOffers({
    offers,
    galleries,
    addUnit,
    disabled,
}: {
    offers: Offer[];
    galleries: UnitGallery[];
    addUnit: (offer: Offer) => void;
    disabled: boolean;
}) {
    const byType = new Map<number, Offer[]>();
    for (const offer of offers) {
        const rates = byType.get(offer.unit_type_id);
        if (rates) rates.push(offer);
        else byType.set(offer.unit_type_id, [offer]);
    }
    return (
        <div className="grid gap-4 sm:grid-cols-2">
            {Array.from(byType, ([id, rates]) => (
                <Card key={id}>
                    <CardHeader>
                        <CardTitle>{rates[0]?.unit_type}</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-4">
                        <Gallery gallery={galleries.find((gallery) => gallery.unit_type_id === id)} />
                        {rates.map((offer) => (
                            <div key={offer.rate_plan_id} className="flex flex-wrap items-center justify-between gap-4">
                                <div>
                                    <p>{offer.rate_plan}</p>
                                    <p className="text-sm tabular-nums text-muted-foreground">
                                        {bookingMoney(offer.currency, offer.total)} per unit
                                    </p>
                                </div>
                                <Button variant="outline" disabled={disabled} onClick={() => addUnit(offer)}>
                                    Add unit
                                </Button>
                            </div>
                        ))}
                    </CardContent>
                </Card>
            ))}
        </div>
    );
}

function Gallery({ gallery }: { gallery?: UnitGallery }) {
    if (!gallery) return null;
    return (
        <>
            {gallery.photos.length > 0 && (
                <ul className="grid grid-cols-2 gap-2">
                    {gallery.photos.map((photo) => (
                        <li key={photo.id}>
                            <a href={photo.url} target="_blank" rel="noreferrer">
                                <img
                                    src={photo.url}
                                    alt={photo.alt_text}
                                    loading="lazy"
                                    className="aspect-4/3 w-full rounded-lg object-cover"
                                />
                            </a>
                        </li>
                    ))}
                </ul>
            )}
            {gallery.amenities.length > 0 && (
                <p className="text-sm text-muted-foreground">{gallery.amenities.join(' · ')}</p>
            )}
        </>
    );
}

export function BookingBasket({
    items,
    updateGuests,
    removeUnit,
    review,
    busy,
}: {
    items: BasketItem[];
    updateGuests: (key: string, selection: BookingSelection) => void;
    removeUnit: (key: string) => void;
    review: (event: FormEvent<HTMLFormElement>) => void;
    busy: boolean;
}) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>
                    Your booking · {items.length} {items.length === 1 ? 'unit' : 'units'}
                </CardTitle>
            </CardHeader>
            <CardContent>
                <form onSubmit={review} className="grid gap-3">
                    {items.map((item) => (
                        <div key={item.key} className="flex flex-wrap items-end gap-3 border-b pb-3">
                            <div className="grow">
                                <p className="font-medium">{item.offer.unit_type}</p>
                                <p className="text-sm text-muted-foreground">{item.offer.rate_plan}</p>
                            </div>
                            <div className="w-20">
                                <Label htmlFor={`adults-${item.key}`}>Adults</Label>
                                <Input
                                    id={`adults-${item.key}`}
                                    type="number"
                                    min={1}
                                    max={50}
                                    required
                                    value={item.selection.adults || ''}
                                    disabled={busy}
                                    onChange={(event) =>
                                        updateGuests(item.key, {
                                            ...item.selection,
                                            adults: Number(event.target.value),
                                        })
                                    }
                                />
                            </div>
                            <div className="w-20">
                                <Label htmlFor={`children-${item.key}`}>Children</Label>
                                <Input
                                    id={`children-${item.key}`}
                                    type="number"
                                    min={0}
                                    max={50}
                                    required
                                    value={item.selection.children}
                                    disabled={busy}
                                    onChange={(event) =>
                                        updateGuests(item.key, {
                                            ...item.selection,
                                            children: Number(event.target.value),
                                        })
                                    }
                                />
                            </div>
                            <Button type="button" variant="ghost" disabled={busy} onClick={() => removeUnit(item.key)}>
                                Remove
                            </Button>
                        </div>
                    ))}
                    <div>
                        <Button type="submit" loading={busy}>
                            Review booking
                        </Button>
                    </div>
                </form>
            </CardContent>
        </Card>
    );
}
