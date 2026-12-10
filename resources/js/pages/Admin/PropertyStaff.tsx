import { CheckCheck, Search, Users } from 'lucide-react';
import { useState } from 'react';

import { PropertyShell } from '@/components/pms/admin/property/shell';
import { formatDate, type Shell } from '@/components/pms/admin/property/types';
import { EmptyState } from '@/components/pms/empty-state';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

type Person = {
    name: string;
    email: string;
    role: string;
    verified: boolean;
    deactivated: boolean;
    joined_at: string;
    deactivated_at: string | null;
};

const filters = [
    { id: 'all', label: 'All' },
    { id: 'active', label: 'Active' },
    { id: 'deactivated', label: 'Deactivated' },
] as const;

const initials = (name: string) =>
    name
        .split(' ')
        .filter(Boolean)
        .slice(0, 2)
        .map((word) => word[0].toUpperCase())
        .join('');

export default function PropertyStaff({ shell, staff }: { shell: Shell; staff: Person[] }) {
    const [search, setSearch] = useState('');
    const [filter, setFilter] = useState<(typeof filters)[number]['id']>('all');
    const needle = search.trim().toLowerCase();
    const shown = staff.filter(
        (person) =>
            (filter === 'all' || (filter === 'deactivated') === person.deactivated) &&
            (!needle || person.name.toLowerCase().includes(needle) || person.email.toLowerCase().includes(needle)),
    );
    const count = (id: string) =>
        id === 'all' ? staff.length : staff.filter((p) => (id === 'deactivated') === p.deactivated).length;

    if (staff.length === 0) {
        return (
            <PropertyShell shell={shell} tab="staff">
                <EmptyState
                    icon={Users}
                    title="Nobody has access yet"
                    description="Invite the owner from the Manage menu. They can then add their own team."
                />
            </PropertyShell>
        );
    }
    return (
        <PropertyShell shell={shell} tab="staff">
            <p className="text-sm text-muted-foreground">
                Everyone with access to this property, and the role they hold there.
            </p>
            <div className="flex flex-wrap items-center gap-3">
                <nav aria-label="Filter by status" className="flex flex-wrap gap-1.5">
                    {filters.map(({ id, label }) => (
                        <button
                            key={id}
                            type="button"
                            aria-pressed={filter === id}
                            onClick={() => setFilter(id)}
                            className="flex items-center gap-2 rounded-full border px-3 py-1.5 text-sm font-medium transition-colors hover:bg-muted aria-pressed:border-primary/30 aria-pressed:bg-primary/10 aria-pressed:text-primary"
                        >
                            {label}
                            <span className="text-xs tabular-nums opacity-70">{count(id)}</span>
                        </button>
                    ))}
                </nav>
                <div className="relative w-full sm:ml-auto sm:w-72">
                    <Search
                        aria-hidden
                        className="pointer-events-none absolute top-1/2 left-3 z-10 size-4.5 -translate-y-1/2 text-muted-foreground"
                    />
                    <Input
                        aria-label="Search staff"
                        value={search}
                        onChange={(event) => setSearch(event.target.value)}
                        placeholder="Search name or email"
                        className="[&_input]:ps-9 sm:[&_input]:h-10 sm:[&_input]:leading-10"
                    />
                </div>
            </div>
            <div className="overflow-hidden rounded-xl border bg-card shadow-xs/5">
                <Table>
                    <TableHeader className="bg-muted/40">
                        <TableRow>
                            <TableHead>Name</TableHead>
                            <TableHead>Role</TableHead>
                            <TableHead className="hidden md:table-cell">Email verified</TableHead>
                            <TableHead>Status</TableHead>
                            <TableHead className="hidden sm:table-cell">Joined</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {shown.map((person) => (
                            <TableRow key={person.email}>
                                <TableCell>
                                    <div className="flex items-center gap-3">
                                        <span
                                            aria-hidden
                                            className="grid size-9 shrink-0 place-items-center rounded-full bg-primary/10 text-xs font-semibold text-primary"
                                        >
                                            {initials(person.name)}
                                        </span>
                                        <span className="grid">
                                            <span className="font-medium">{person.name}</span>
                                            <span className="text-xs text-muted-foreground">{person.email}</span>
                                        </span>
                                    </div>
                                </TableCell>
                                <TableCell>{person.role}</TableCell>
                                <TableCell className="hidden md:table-cell">
                                    {person.verified ? (
                                        <span className="inline-flex items-center gap-1.5">
                                            <CheckCheck aria-hidden className="size-4 text-success" /> Verified
                                        </span>
                                    ) : (
                                        <span className="text-muted-foreground">Not yet</span>
                                    )}
                                </TableCell>
                                <TableCell>
                                    {person.deactivated ? (
                                        <Badge variant="secondary">
                                            Deactivated {formatDate(person.deactivated_at)}
                                        </Badge>
                                    ) : (
                                        <span className="inline-flex items-center gap-1.5">
                                            <span aria-hidden className="size-2 rounded-full bg-success" /> Active
                                        </span>
                                    )}
                                </TableCell>
                                <TableCell className="hidden tabular-nums sm:table-cell">
                                    {formatDate(person.joined_at)}
                                </TableCell>
                            </TableRow>
                        ))}
                        {shown.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={5}>No one matches this search.</TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                </Table>
            </div>
        </PropertyShell>
    );
}
