import { Head, Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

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
    termsDocumentName?: string;
    termsLocale?: string;
    termsVersion?: number;
    termsTitle: string;
    termsBody: string;
    tickedItems: string[];
    signerName: string;
    signedAt: string;
};

type LocaleLink = { value: string; label: string; url: string };

type Props = {
    propertyName: string;
    stay: { reference: string; arrivalDate: string; departureDate: string };
    guestName: string;
    card: { number: string; status: BadgeData; isSigned: boolean; snapshot: SnapshotData | null };
    terms: {
        document: { id: number; name: string };
        terms: { id: number; title: string; body: string; version: number };
        items: { id: number; label: string }[];
    };
    locale: string;
    locales: LocaleLink[];
    labels: Record<string, string>;
    urls: { preCheckIn: string; signCard: string };
};

export default function GuestRegistrationCard({
    propertyName,
    stay,
    guestName,
    card,
    terms,
    locale,
    locales,
    labels,
    urls,
}: Props) {
    const [ticked, setTicked] = useState<number[]>([]);
    const canvasRef = useRef<HTMLCanvasElement | null>(null);
    const [drawing, setDrawing] = useState(false);

    const form = useForm<{
        locale: string;
        signer_name: string;
        ticked_item_ids: number[];
        marketing_consent: boolean;
        signature: File | null;
    }>({
        locale,
        signer_name: guestName,
        ticked_item_ids: [],
        marketing_consent: false,
        signature: null,
    });

    useEffect(() => {
        // Reset ticks whenever the resolved terms version or language changes because wording changed.
        setTicked([]);
        form.setData('locale', locale);
        form.setData('ticked_item_ids', []);
    }, [terms.terms.id, locale]);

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
            form.transform((data) => ({
                ...data,
                locale,
                ticked_item_ids: ticked,
                signature: blob ? new File([blob], 'signature.png', { type: 'image/png' }) : null,
            }));
            form.post(urls.signCard, { forceFormData: true });
        }, 'image/png');
    }

    const t = (key: string, fallback: string) => labels?.[key] ?? fallback;

    return (
        <GuestLayout propertyName={propertyName}>
            <Head title={`${t('title', 'Registration card')} · ${card.number}`} />

            <Card>
                <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                    <div>
                        <CardTitle>
                            {t('title', 'Registration card')} {card.number}
                        </CardTitle>
                        <CardDescription className="tabular-nums">
                            {stay.reference} · {stay.arrivalDate} to {stay.departureDate}
                        </CardDescription>
                    </div>
                    <div className="flex items-center gap-2">
                        {!card.isSigned && locales.length > 1 && (
                            <div className="flex items-center gap-1" aria-label={t('language', 'Language')}>
                                {locales.map((item) => (
                                    <Link
                                        key={item.value}
                                        href={item.url}
                                        preserveState
                                        preserveScroll
                                        className={buttonVariants({
                                            size: 'sm',
                                            variant: item.value === locale ? 'default' : 'outline',
                                        })}
                                    >
                                        {item.label}
                                    </Link>
                                ))}
                            </div>
                        )}
                        <StatusBadge badge={card.status} />
                    </div>
                </CardHeader>
                {card.isSigned && card.snapshot ? (
                    <CardContent className="flex flex-col gap-3 text-sm">
                        <p className="font-medium text-success">
                            {t('signedBanner', 'Pre-check-in complete. Your registration card is signed.')}
                        </p>
                        <div className="rounded-md border p-3">
                            <div>
                                {t('guest', 'Guest')}: {card.snapshot.guestName}
                            </div>
                            {card.snapshot.maskedId && (
                                <div>
                                    {t('identity', 'Identity')}: {card.snapshot.maskedId}
                                </div>
                            )}
                            <div>
                                {t('signedBy', 'Signed by')}: {card.snapshot.signerName}
                            </div>
                            <div className="text-xs text-muted-foreground tabular-nums">
                                {t('signedAt', 'Signed at')}: {card.snapshot.signedAt}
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
                                <Label htmlFor="signer_name">
                                    {t('signerName', 'Full name (signature confirmation)')}
                                </Label>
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
                                    <Label>{t('signature', 'Signature')}</Label>
                                    <Button type="button" size="sm" variant="ghost" onClick={clearPad}>
                                        {t('clear', 'Clear')}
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
                                    {t('backToDetails', 'Back to details')}
                                </Link>
                                <Button
                                    type="submit"
                                    disabled={ticked.length < terms.items.length || !form.data.signer_name.trim()}
                                    loading={form.processing}
                                >
                                    {t('signButton', 'Sign registration card')}
                                </Button>
                            </div>
                        </form>
                    </CardContent>
                )}
            </Card>
        </GuestLayout>
    );
}
