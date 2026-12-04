import { Head, Link, useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { GuestLayout } from '@/layouts/guest-layout';
import type { BadgeData } from '@/types/pms';

type SnapshotData = {
    propertyName: string;
    cardNumber: string;
    stayReference: string;
    unitName: string;
    unitTypeName: string;
    arrivalDate: string;
    departureDate: string;
    guestName: string;
    maskedId?: string;
    termsTitle: string;
    termsBody: string;
    tickedItems: string[];
    signerName: string;
    signedAt: string;
};

type Props = {
    propertyName: string;
    stay: { reference: string; arrivalDate: string; departureDate: string };
    guestName: string;
    card: { number: string; status: BadgeData; isSigned: boolean; snapshot: SnapshotData | null };
    terms: {
        terms: { id: number; title: string; body: string; version: number };
        items: { id: number; label: string }[];
    };
    urls: { preCheckIn: string; signCard: string };
};

export default function GuestRegistrationCard({ propertyName, stay, guestName, card, terms, urls }: Props) {
    const [ticked, setTicked] = useState<number[]>([]);
    const canvasRef = useRef<HTMLCanvasElement | null>(null);
    const [drawing, setDrawing] = useState(false);

    const form = useForm<{
        signer_name: string;
        ticked_item_ids: number[];
        marketing_consent: boolean;
        signature: File | null;
    }>({
        signer_name: guestName,
        ticked_item_ids: [],
        marketing_consent: false,
        signature: null,
    });

    function toggleItem(id: number) {
        setTicked((prev) => {
            const next = prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id];
            form.setData('ticked_item_ids', next);
            return next;
        });
    }

    function clearPad() {
        const ctx = canvasRef.current?.getContext('2d');
        if (ctx && canvasRef.current) {
            ctx.clearRect(0, 0, canvasRef.current.width, canvasRef.current.height);
        }
    }

    function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        const canvas = canvasRef.current;
        if (!canvas) {
            form.post(urls.signCard);
            return;
        }
        canvas.toBlob((blob) => {
            if (blob) {
                form.transform((data) => ({
                    ...data,
                    ticked_item_ids: ticked,
                    signature: new File([blob], 'signature.png', { type: 'image/png' }),
                }));
            }
            form.post(urls.signCard, { forceFormData: true });
        }, 'image/png');
    }

    return (
        <GuestLayout propertyName={propertyName}>
            <Head title={`Registration card · ${card.number}`} />

            <Card>
                <CardHeader className="flex flex-row items-center justify-between gap-2">
                    <div>
                        <CardTitle>Registration card {card.number}</CardTitle>
                        <CardDescription className="tabular-nums">
                            {stay.reference} · {stay.arrivalDate} to {stay.departureDate}
                        </CardDescription>
                    </div>
                    <StatusBadge badge={card.status} />
                </CardHeader>
                {card.isSigned && card.snapshot ? (
                    <CardContent className="flex flex-col gap-3 text-sm">
                        <p className="font-medium text-success">
                            Pre-check-in complete. Your registration card is signed.
                        </p>
                        <div className="rounded-md border p-3">
                            <div>Guest: {card.snapshot.guestName}</div>
                            {card.snapshot.maskedId && <div>Identity: {card.snapshot.maskedId}</div>}
                            <div>Signed by: {card.snapshot.signerName}</div>
                            <div className="text-xs text-muted-foreground tabular-nums">
                                Signed at: {card.snapshot.signedAt}
                            </div>
                        </div>
                    </CardContent>
                ) : (
                    <CardContent>
                        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
                            <div className="rounded-md border p-3 text-sm">
                                <h2 className="mb-1 font-medium">{terms.terms.title}</h2>
                                <p className="whitespace-pre-line text-muted-foreground">{terms.terms.body}</p>
                            </div>

                            <div className="flex flex-col gap-2">
                                {terms.items.map((item) => (
                                    <label key={item.id} className="flex items-start gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            checked={ticked.includes(item.id)}
                                            onChange={() => toggleItem(item.id)}
                                            className="mt-1"
                                        />
                                        <span>{item.label}</span>
                                    </label>
                                ))}
                                {form.errors.ticked_item_ids && (
                                    <p className="text-xs text-destructive">{form.errors.ticked_item_ids}</p>
                                )}
                            </div>

                            <div className="flex flex-col gap-1">
                                <Label htmlFor="signer_name">Full name (signature confirmation)</Label>
                                <Input
                                    id="signer_name"
                                    value={form.data.signer_name}
                                    onChange={(e) => form.setData('signer_name', e.target.value)}
                                    required
                                />
                                {form.errors.signer_name && (
                                    <p className="text-xs text-destructive">{form.errors.signer_name}</p>
                                )}
                            </div>

                            <div className="flex flex-col gap-1">
                                <div className="flex items-center justify-between">
                                    <Label>Signature</Label>
                                    <Button type="button" size="sm" variant="ghost" onClick={clearPad}>
                                        Clear
                                    </Button>
                                </div>
                                <canvas
                                    ref={canvasRef}
                                    width={520}
                                    height={140}
                                    onPointerDown={(e) => {
                                        setDrawing(true);
                                        const ctx = canvasRef.current?.getContext('2d');
                                        const rect = canvasRef.current?.getBoundingClientRect();
                                        if (ctx && rect) {
                                            ctx.beginPath();
                                            ctx.moveTo(e.clientX - rect.left, e.clientY - rect.top);
                                        }
                                    }}
                                    onPointerMove={(e) => {
                                        if (!drawing) return;
                                        const ctx = canvasRef.current?.getContext('2d');
                                        const rect = canvasRef.current?.getBoundingClientRect();
                                        if (ctx && rect) {
                                            ctx.lineTo(e.clientX - rect.left, e.clientY - rect.top);
                                            ctx.stroke();
                                        }
                                    }}
                                    onPointerUp={() => setDrawing(false)}
                                    className="w-full touch-none rounded-md border bg-background"
                                />
                            </div>

                            <div className="flex items-center justify-between gap-2">
                                <Link
                                    href={urls.preCheckIn}
                                    className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                >
                                    Back to details
                                </Link>
                                <Button
                                    type="submit"
                                    disabled={ticked.length < terms.items.length || !form.data.signer_name.trim()}
                                    loading={form.processing}
                                >
                                    Sign registration card
                                </Button>
                            </div>
                        </form>
                    </CardContent>
                )}
            </Card>
        </GuestLayout>
    );
}
