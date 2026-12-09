import { AssistantChat } from '@/components/pms/ai-assistant/assistant-chat';
import { useState, type FormEvent } from 'react';

import {
    bookingRequest,
    type BookingSelection,
    type Offer,
    type Search,
    type UnitGallery,
} from '@/components/pms/booking/booking-api';
import { BookingCheckout } from '@/components/pms/booking/checkout';
import { BookingOffers, BookingBasket, type BasketItem } from '@/components/pms/booking/basket';
import { FindBooking } from '@/components/pms/booking/find-booking';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { cn } from '@/lib/utils';

type Content = { id: number; kind: 'amenity' | 'nearby'; name: string; description: string; url: string };
type Props = {
    title: string;
    description: string;
    template: 'classic' | 'editorial';
    hero: string;
    location?: string;
    api: string;
    chatUrl?: string;
    chatContact?: string;
    content: Content[];
    testMode: boolean;
    unit_galleries?: UnitGallery[];
};

export default function Site({
    title,
    description,
    template,
    hero,
    location,
    api,
    chatUrl,
    chatContact,
    content,
    testMode,
    unit_galleries = [],
}: Props) {
    const [search, setSearch] = useState<Search>();
    const [offers, setOffers] = useState<Offer[]>();
    const [selected, setSelected] = useState<Offer>();
    const [busy, setBusy] = useState(false);
    const [basket, setBasket] = useState<BasketItem[]>([]);
    const [message, setMessage] = useState('');
    const editorial = template === 'editorial';

    async function find(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const fields = new FormData(event.currentTarget);
        const arrival = fields.get('arrival');
        const departure = fields.get('departure');
        const adults = fields.get('adults');
        const children = fields.get('children');
        if (
            typeof arrival !== 'string' ||
            typeof departure !== 'string' ||
            typeof adults !== 'string' ||
            typeof children !== 'string'
        ) {
            return;
        }
        const next = { arrival, departure, adults: Number(adults), children: Number(children) };
        const query = new URLSearchParams({ arrival, departure, adults, children });
        setBusy(true);
        setMessage('');
        setOffers(undefined);
        setSelected(undefined);
        setBasket([]);
        try {
            const result = await bookingRequest<{ offers: Offer[] }>(`${api}/availability?${query}`);
            setOffers(result.offers);
            setSearch(next);
        } catch (error) {
            setMessage(error instanceof Error ? error.message : 'Please try again.');
        } finally {
            setBusy(false);
        }
    }

    function addUnit(offer: Offer) {
        if (!search) return;
        setBasket((items) =>
            items.length < 50
                ? [
                      ...items,
                      {
                          key: crypto.randomUUID(),
                          offer,
                          selection: {
                              unit_type_id: offer.unit_type_id,
                              rate_plan_id: offer.rate_plan_id,
                              adults: search.adults,
                              children: search.children,
                          },
                      },
                  ]
                : items,
        );
    }

    function updateGuests(key: string, selection: BookingSelection) {
        setBasket((items) => items.map((item) => (item.key === key ? { ...item, selection } : item)));
    }

    async function reviewBasket(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (!search || basket.length === 0) return;
        setBusy(true);
        setMessage('');
        try {
            setSelected(
                await bookingRequest<Offer>(`${api}/quote`, 'POST', {
                    ...search,
                    lines: basket.map((item) => item.selection),
                }),
            );
        } catch (error) {
            setMessage(error instanceof Error ? error.message : 'Please try again.');
        } finally {
            setBusy(false);
        }
    }

    return (
        <div className="min-h-screen bg-background text-foreground">
            <main className="mx-auto flex max-w-6xl flex-col gap-10 px-5 py-10 sm:px-8 sm:py-16">
                <header className={cn('grid items-center gap-8', hero && !editorial && 'lg:grid-cols-2')}>
                    <div className="flex flex-col gap-4">
                        {location && <p className="text-sm font-medium text-muted-foreground">{location}</p>}
                        <h1
                            className={cn(
                                'font-semibold tracking-tight',
                                editorial ? 'max-w-3xl text-6xl sm:text-7xl' : 'text-4xl sm:text-6xl',
                            )}
                        >
                            {title}
                        </h1>
                        {description && (
                            <p className="max-w-prose whitespace-pre-line text-lg text-muted-foreground">
                                {description}
                            </p>
                        )}
                    </div>
                    {hero && (
                        <img
                            src={hero}
                            alt={title}
                            className={cn('w-full rounded-2xl object-cover', editorial ? 'aspect-3/1' : 'aspect-4/3')}
                        />
                    )}
                </header>
                <section className="grid gap-4" aria-label="Find a stay">
                    {testMode && (
                        <p className="rounded-lg border border-warning/40 bg-warning/10 px-4 py-3 text-sm">
                            Test payments are enabled for this booking website.
                        </p>
                    )}
                    {selected && search ? (
                        <BookingCheckout
                            api={api}
                            property={title}
                            search={search}
                            initialOffer={selected}
                            selections={basket.map((item) => item.selection)}
                            close={() => setSelected(undefined)}
                        />
                    ) : (
                        <>
                            <Card>
                                <CardHeader>
                                    <CardTitle>Find a stay</CardTitle>
                                </CardHeader>
                                <CardContent>
                                    <SearchForm search={search} busy={busy} submit={(event) => void find(event)} />
                                </CardContent>
                            </Card>
                            {message && <p role="alert">{message}</p>}
                            {offers?.length === 0 && (
                                <p role="status">
                                    No units match those dates and guests. Try different dates or a smaller party.
                                </p>
                            )}
                            <BookingOffers
                                offers={offers ?? []}
                                galleries={unit_galleries}
                                addUnit={addUnit}
                                disabled={busy || basket.length >= 50}
                            />
                            {basket.length > 0 && (
                                <BookingBasket
                                    items={basket}
                                    updateGuests={updateGuests}
                                    removeUnit={(key) => setBasket((items) => items.filter((item) => item.key !== key))}
                                    review={(event) => void reviewBasket(event)}
                                    busy={busy}
                                />
                            )}
                        </>
                    )}
                </section>
                {chatUrl && <AssistantChat url={chatUrl} contact={chatContact} persist />}
                <FindBooking api={api} />
                <ContentSection title="Amenities" items={content.filter((item) => item.kind === 'amenity')} />
                <ContentSection title="Nearby places" items={content.filter((item) => item.kind === 'nearby')} />
            </main>
        </div>
    );
}

function SearchForm({
    search,
    busy,
    submit,
}: {
    search?: Search;
    busy: boolean;
    submit: (event: FormEvent<HTMLFormElement>) => void;
}) {
    return (
        <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5 lg:items-end">
            <div className="grid gap-1">
                <Label htmlFor="book-arrival">Check-in</Label>
                <Input type="date" id="book-arrival" name="arrival" defaultValue={search?.arrival} required />
            </div>
            <div className="grid gap-1">
                <Label htmlFor="book-departure">Check-out</Label>
                <Input type="date" id="book-departure" name="departure" defaultValue={search?.departure} required />
            </div>
            <div className="grid gap-1">
                <Label htmlFor="book-adults">Adults per unit</Label>
                <Input
                    type="number"
                    id="book-adults"
                    name="adults"
                    min={1}
                    max={50}
                    defaultValue={search?.adults ?? 2}
                    required
                />
            </div>
            <div className="grid gap-1">
                <Label htmlFor="book-children">Children per unit</Label>
                <Input
                    type="number"
                    id="book-children"
                    name="children"
                    min={0}
                    max={50}
                    defaultValue={search?.children ?? 0}
                    required
                />
            </div>
            <Button type="submit" loading={busy}>
                Check availability
            </Button>
        </form>
    );
}

function ContentSection({ title, items }: { title: string; items: Content[] }) {
    if (!items.length) return null;
    return (
        <section className="flex flex-col gap-4">
            <h2 className="text-2xl font-semibold tracking-tight">{title}</h2>
            <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {items.map((item) => (
                    <li key={item.id} className="rounded-xl border p-4">
                        {item.url ? (
                            <a href={item.url} rel="noreferrer" className="font-medium underline">
                                {item.name}
                            </a>
                        ) : (
                            <span className="font-medium">{item.name}</span>
                        )}
                        {item.description && <p className="mt-1 text-sm text-muted-foreground">{item.description}</p>}
                    </li>
                ))}
            </ul>
        </section>
    );
}
