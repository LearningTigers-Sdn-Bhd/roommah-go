import { Form } from '@inertiajs/react';
import { Banknote, LifeBuoy, Search, UserX } from 'lucide-react';
import { useState } from 'react';

import type { Shell } from '@/components/pms/admin/property/types';
import { EmptyState } from '@/components/pms/empty-state';
import { ModalFrame } from '@/components/pms/modal-frame';
import { Button } from '@/components/ui/button';
import { DialogClose } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';

const reasons = ['Onboarding help', 'Support', 'Setup check'] as const;
// Past this many people the list gets a search box. It scrolls inside the modal either way.
const SEARCH_FROM = 6;

const initials = (name: string) =>
    name
        .split(' ')
        .filter(Boolean)
        .slice(0, 2)
        .map((word) => word[0].toUpperCase())
        .join('');

export function SupportAccessDialog({
    shell,
    open,
    onOpenChange,
}: {
    shell: Shell;
    open: boolean;
    onOpenChange: (open: boolean) => void;
}) {
    const [choice, setChoice] = useState<(typeof reasons)[number]>('Support');
    const [note, setNote] = useState('');
    const [query, setQuery] = useState('');
    const [staffId, setStaffId] = useState<number | null>(null);
    const maxNote = 240 - choice.length - 2;
    const staff = shell.support_staff;
    const selected = staffId ?? staff[0]?.id;
    const needle = query.trim().toLowerCase();
    const shown = staff.filter(
        (person) =>
            !needle || person.name.toLowerCase().includes(needle) || person.email.toLowerCase().includes(needle),
    );
    return (
        <ModalFrame
            open={open}
            onOpenChange={onOpenChange}
            icon={LifeBuoy}
            title="Support access"
            description="Sign in as a staff member to help them. Access lasts 30 minutes, and the owner gets a summary afterwards."
            wide
        >
            {staff.length === 0 ? (
                <div className="mt-5">
                    <EmptyState
                        bare
                        compact
                        icon={UserX}
                        title="No staff account can be used"
                        description="A staff member needs to be active and to have set their own password first."
                    />
                </div>
            ) : (
                <Form
                    action={`/admin/properties/${shell.code}/support-access`}
                    method="post"
                    className="mt-6 grid gap-5 text-left"
                    transform={() => ({
                        staff_id: selected,
                        reason: note.trim() ? `${choice}: ${note.trim()}` : choice,
                    })}
                >
                    {({ errors, processing }) => (
                        <>
                            <fieldset className="grid gap-2">
                                <legend className="mb-1 flex w-full items-center justify-between text-sm font-medium">
                                    Who do you want to help?
                                    <span className="text-xs font-normal text-muted-foreground">
                                        {staff.length} {staff.length === 1 ? 'person' : 'people'}
                                    </span>
                                </legend>
                                {staff.length > SEARCH_FROM && (
                                    <div className="relative">
                                        <Search
                                            aria-hidden
                                            className="pointer-events-none absolute top-1/2 left-3 z-10 size-4 -translate-y-1/2 text-muted-foreground"
                                        />
                                        <Input
                                            aria-label="Search staff"
                                            value={query}
                                            onChange={(event) => setQuery(event.target.value)}
                                            placeholder="Search name or email"
                                            className="[&_input]:ps-9"
                                        />
                                    </div>
                                )}
                                <div className="grid max-h-[min(15rem,30dvh)] gap-2 overflow-y-auto overscroll-contain pr-1">
                                    {shown.map((person) => (
                                        <label
                                            key={person.id}
                                            className="flex cursor-pointer items-center gap-3 rounded-xl border p-3 transition-colors hover:bg-muted/50 has-checked:border-primary has-checked:bg-primary/5"
                                        >
                                            <input
                                                type="radio"
                                                name="staff_choice"
                                                className="sr-only"
                                                checked={selected === person.id}
                                                onChange={() => setStaffId(person.id)}
                                            />
                                            <span
                                                aria-hidden
                                                className="grid size-9 shrink-0 place-items-center rounded-full bg-primary/10 text-xs font-semibold text-primary"
                                            >
                                                {initials(person.name)}
                                            </span>
                                            <span className="grid min-w-0">
                                                <span className="truncate text-sm font-medium">{person.name}</span>
                                                <span className="truncate text-xs text-muted-foreground">
                                                    {person.email}
                                                </span>
                                            </span>
                                        </label>
                                    ))}
                                    {shown.length === 0 && (
                                        <p className="py-6 text-center text-sm text-muted-foreground">
                                            No one matches that search.
                                        </p>
                                    )}
                                </div>
                            </fieldset>
                            <fieldset className="grid gap-2">
                                <legend className="mb-1 text-sm font-medium">Reason</legend>
                                <div className="flex flex-wrap gap-2">
                                    {reasons.map((item) => (
                                        <label
                                            key={item}
                                            className="cursor-pointer rounded-full border px-3.5 py-1.5 text-sm font-medium transition-colors hover:bg-muted has-checked:border-primary/40 has-checked:bg-primary/10 has-checked:text-primary"
                                        >
                                            <input
                                                type="radio"
                                                name="reason_choice"
                                                className="sr-only"
                                                checked={choice === item}
                                                onChange={() => setChoice(item)}
                                            />
                                            {item}
                                        </label>
                                    ))}
                                </div>
                            </fieldset>
                            <div className="grid gap-1.5">
                                <label htmlFor="support-note" className="text-sm font-medium">
                                    Note
                                </label>
                                <textarea
                                    id="support-note"
                                    value={note}
                                    onChange={(event) => setNote(event.target.value)}
                                    maxLength={maxNote}
                                    rows={3}
                                    placeholder="Optional, for example: fix a duplicated deposit"
                                    className="min-h-20 resize-none rounded-xl border bg-background px-3 py-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/24"
                                />
                                {(errors.reason || errors.staff_id) && (
                                    <p className="text-sm text-destructive">{errors.reason || errors.staff_id}</p>
                                )}
                            </div>
                            <div className="flex items-start gap-3 rounded-xl bg-muted/50 p-3 text-sm">
                                <Banknote aria-hidden className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
                                <p>
                                    <span className="font-medium">Money:</span>{' '}
                                    {shell.support_money
                                        ? 'refunds and voids are allowed by the owner.'
                                        : 'refunds and voids are not allowed by the owner.'}
                                </p>
                            </div>
                            <div className="grid grid-cols-2 gap-3">
                                <DialogClose render={<Button variant="outline" size="lg" type="button" />}>
                                    Cancel
                                </DialogClose>
                                <Button type="submit" size="lg" loading={processing}>
                                    Start access
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </ModalFrame>
    );
}
