import { Eye, EyeOff } from 'lucide-react';
import { useState } from 'react';

import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export type OwnerSetup = 'link' | 'password';

const choices: [OwnerSetup, string, string][] = [
    [
        'link',
        'Email setup link',
        'We email the owner a secure link, valid for seven days, to choose their own password.',
    ],
    [
        'password',
        'Set initial password',
        'You set a password now and share it with the owner separately. It is never emailed.',
    ],
];

const tall = '[&_input]:sm:h-10 [&_input]:sm:leading-10';

// The first owner of a new property: who they are and how they get in. Leave name and email empty to invite later.
export function OwnerSetupFields({
    setup,
    onSetup,
    errors,
}: {
    setup: OwnerSetup;
    onSetup: (setup: OwnerSetup) => void;
    errors: Record<string, string>;
}) {
    const [show, setShow] = useState(false);
    return (
        <>
            <div className="grid gap-1.5">
                <Label htmlFor="owner-name">Owner name</Label>
                <Input id="owner-name" name="owner_name" maxLength={200} className={tall} />
                {errors.owner_name && <p className="text-sm text-destructive">{errors.owner_name}</p>}
            </div>
            <div className="grid gap-1.5">
                <Label htmlFor="owner-email">Owner email</Label>
                <Input
                    id="owner-email"
                    name="owner_email"
                    type="email"
                    maxLength={255}
                    placeholder="owner@example.com"
                    className={tall}
                />
                {errors.owner_email && <p className="text-sm text-destructive">{errors.owner_email}</p>}
            </div>
            <div role="radiogroup" aria-label="Account setup" className="grid gap-2">
                <span className="text-sm font-medium">Account setup</span>
                {choices.map(([value, title, note]) => (
                    <button
                        key={value}
                        type="button"
                        role="radio"
                        aria-checked={setup === value}
                        onClick={() => onSetup(value)}
                        className="flex items-start gap-3 rounded-xl border bg-card p-3.5 text-left transition-colors hover:bg-muted/50 aria-checked:border-primary aria-checked:bg-primary/5"
                    >
                        <span
                            aria-hidden
                            className={
                                'mt-0.5 grid size-4 shrink-0 place-items-center rounded-full border ' +
                                (setup === value ? 'border-primary' : 'border-input')
                            }
                        >
                            {setup === value && <span className="size-2 rounded-full bg-primary" />}
                        </span>
                        <span className="grid gap-0.5">
                            <span className="text-sm font-medium">{title}</span>
                            <span className="text-xs text-muted-foreground">{note}</span>
                        </span>
                    </button>
                ))}
            </div>
            {setup === 'password' && (
                <>
                    <div className="grid gap-1.5">
                        <Label htmlFor="initial-password">Initial password</Label>
                        <div className="relative">
                            <Input
                                id="initial-password"
                                name="initial_password"
                                type={show ? 'text' : 'password'}
                                autoComplete="new-password"
                                minLength={8}
                                className={'[&_input]:pe-10 ' + tall}
                            />
                            <button
                                type="button"
                                aria-label={show ? 'Hide password' : 'Show password'}
                                onClick={() => setShow((current) => !current)}
                                className="absolute top-1/2 right-2 z-10 grid size-7 -translate-y-1/2 place-items-center rounded-md text-muted-foreground hover:bg-muted"
                            >
                                {show ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
                            </button>
                        </div>
                        <p className="text-xs text-muted-foreground">
                            At least 8 characters. The owner must change it the first time they sign in.
                        </p>
                        {errors.initial_password && (
                            <p className="text-sm text-destructive">{errors.initial_password}</p>
                        )}
                    </div>
                    <label className="flex items-start gap-2.5 text-sm">
                        <input type="checkbox" name="email_verified" className="mt-1 size-4 accent-primary" />
                        <span>
                            Mark the email as verified
                            <span className="block text-xs text-muted-foreground">
                                Only tick this after you have confirmed the owner controls the address. Otherwise we
                                email them a verification link.
                            </span>
                        </span>
                    </label>
                </>
            )}
        </>
    );
}
