import { Trash2Icon } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export type StaffRow = { key: number; name: string; email: string; role_id: number | null; problem?: string | null };

type Props = {
    rows: StaffRow[];
    roleOptions: { value: string; label: string }[];
    errors: Record<string, string[]>;
    locked: boolean;
    update: (key: number, next: Partial<StaffRow>) => void;
    remove: (key: number) => void;
};

export function StaffGrid({ rows, roleOptions, errors, locked, update, remove }: Props) {
    return (
        <div className="grid gap-3">
            {rows.map((row, i) => (
                <fieldset
                    key={row.key}
                    disabled={locked}
                    className="grid items-start gap-2 rounded-md border p-3 sm:grid-cols-4"
                >
                    <legend className="sr-only">Staff member {i + 1}</legend>
                    <div className="grid gap-1.5">
                        <Label htmlFor={`staff-name-${row.key}`}>Name</Label>
                        <Input
                            id={`staff-name-${row.key}`}
                            value={row.name}
                            onChange={(e) => update(row.key, { name: e.target.value })}
                            maxLength={255}
                        />
                        <Problem text={errors[`rows.${i}.name`]?.[0]} />
                    </div>
                    <div className="grid gap-1.5">
                        <Label htmlFor={`staff-email-${row.key}`}>Email</Label>
                        <Input
                            id={`staff-email-${row.key}`}
                            type="email"
                            value={row.email}
                            onChange={(e) => update(row.key, { email: e.target.value })}
                            maxLength={255}
                        />
                        <Problem text={errors[`rows.${i}.email`]?.[0]} />
                    </div>
                    <div className="grid gap-1.5">
                        <Label htmlFor={`staff-role-${row.key}`}>Role</Label>
                        <Select
                            name={`rows.${i}.role_id`}
                            items={roleOptions}
                            disabled={locked}
                            value={row.role_id ? String(row.role_id) : null}
                            onValueChange={(value) =>
                                update(row.key, { role_id: value ? Number(value) : null, problem: null })
                            }
                        >
                            <SelectTrigger id={`staff-role-${row.key}`}>
                                <SelectValue placeholder="Choose role" />
                            </SelectTrigger>
                            <SelectPopup>
                                {roleOptions.map((role) => (
                                    <SelectItem key={role.value} value={role.value}>
                                        {role.label}
                                    </SelectItem>
                                ))}
                            </SelectPopup>
                        </Select>
                        <Problem text={errors[`rows.${i}.role_id`]?.[0] ?? row.problem} />
                    </div>
                    <div className="flex h-full items-start justify-end sm:pt-5">
                        <Button
                            size="icon"
                            variant="ghost"
                            aria-label={`Remove staff member ${i + 1}`}
                            disabled={locked || rows.length === 1}
                            onClick={() => remove(row.key)}
                        >
                            <Trash2Icon />
                        </Button>
                    </div>
                </fieldset>
            ))}
        </div>
    );
}

function Problem({ text }: { text?: string | null }) {
    return text ? (
        <p role="alert" className="text-sm text-destructive-foreground">
            {text}
        </p>
    ) : null;
}
