import { useRef, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type GuestMatch = {
    guest: { id: number; name: string; email: string | null; phone: string | null; blacklisted_at?: string | null };
    reasons: string[];
    strong: boolean;
};

export function guestMatchLabel(reason: string) {
    return (
        {
            name: 'Same name',
            phone: 'Phone',
            email: 'Email',
            identity_document: 'Identity document',
            name_and_date_of_birth: 'Name and date of birth',
        }[reason] ?? reason
    );
}

export function BookingGuestFields({ matchesUrl, error }: { matchesUrl?: string; error?: string }) {
    const [guest, setGuest] = useState({ name: '', email: '', phone: '' });
    const [selection, setSelection] = useState<number | null>(null);
    const [createAnyway, setCreateAnyway] = useState(false);
    const [matches, setMatches] = useState<GuestMatch[]>([]);
    const request = useRef<AbortController | null>(null);

    function change(field: keyof typeof guest, value: string) {
        request.current?.abort();
        setGuest((current) => ({ ...current, [field]: value }));
        setSelection(null);
        setCreateAnyway(false);
        setMatches([]);
    }

    async function lookup() {
        if (!matchesUrl || selection || createAnyway || !Object.values(guest).some((value) => value.trim())) return;
        request.current?.abort();
        const controller = new AbortController();
        request.current = controller;
        try {
            const token = document.cookie.split('; ').find((cookie) => cookie.startsWith('XSRF-TOKEN='));
            const response = await fetch(matchesUrl, {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': decodeURIComponent(token?.slice(11) ?? ''),
                },
                body: JSON.stringify(guest),
                signal: controller.signal,
            });
            if (!response.ok) return;
            const result: { matches: GuestMatch[] } = await response.json();
            setMatches(result.matches);
        } catch {
            if (!controller.signal.aborted) setMatches([]);
        }
    }

    return (
        <div className="grid gap-3">
            <div className="grid gap-4 sm:grid-cols-2">
                <div className="grid gap-1.5">
                    <Label htmlFor="guest_name">Guest name</Label>
                    <Input
                        id="guest_name"
                        name="guest_name"
                        required
                        value={guest.name}
                        onChange={(event) => change('name', event.target.value)}
                        onBlur={() => void lookup()}
                    />
                </div>
                <div className="grid gap-1.5">
                    <Label htmlFor="guest_email">Guest email (optional)</Label>
                    <Input
                        id="guest_email"
                        name="guest_email"
                        type="email"
                        value={guest.email}
                        onChange={(event) => change('email', event.target.value)}
                        onBlur={() => void lookup()}
                    />
                </div>
                <div className="grid gap-1.5">
                    <Label htmlFor="guest_phone">Guest phone (optional)</Label>
                    <Input
                        id="guest_phone"
                        name="guest_phone"
                        type="tel"
                        value={guest.phone}
                        onChange={(event) => change('phone', event.target.value)}
                        onBlur={() => void lookup()}
                    />
                </div>
            </div>
            {selection && <input type="hidden" name="guest_id" value={selection} />}
            {createAnyway && <input type="hidden" name="create_guest_anyway" value="true" />}
            {error && (
                <p role="alert" className="text-sm text-destructive-foreground">
                    {error}
                </p>
            )}
            {selection && (
                <p role="status" className="text-sm">
                    Using existing profile for {guest.name}.
                </p>
            )}
            {matches.length > 0 && !selection && !createAnyway && (
                <div className="grid gap-2 rounded-md border p-3 text-sm">
                    <p className="font-medium">Possible existing guests</p>
                    {matches.map(({ guest: match, reasons }) => (
                        <div className="flex flex-wrap items-center justify-between gap-2" key={match.id}>
                            <span>
                                {match.name} · {reasons.map(guestMatchLabel).join(', ')}
                                {match.blacklisted_at ? ' · Blacklisted' : ''}
                            </span>
                            <Button
                                type="button"
                                size="sm"
                                variant="outline"
                                onClick={() => {
                                    setSelection(match.id);
                                    setGuest({ name: match.name, email: match.email ?? '', phone: match.phone ?? '' });
                                }}
                            >
                                Use existing
                            </Button>
                        </div>
                    ))}
                    <Button
                        type="button"
                        size="sm"
                        className="w-fit"
                        variant="ghost"
                        onClick={() => setCreateAnyway(true)}
                    >
                        Create new anyway
                    </Button>
                </div>
            )}
        </div>
    );
}
