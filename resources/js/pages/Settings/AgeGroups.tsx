import { Head, Link, useForm } from '@inertiajs/react';
import { ArrowDown, ArrowUp, Trash2 } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AppLayout } from '@/layouts/app-layout';

type Group = { id: number | null; label: string; max_age: number | null };

export default function AgeGroups({ code, groups }: { code: string; groups: Group[] }) {
    const form = useForm({ groups });
    const current = form.data.groups;
    const last = current.at(-1)?.max_age;

    function edit(index: number, change: Partial<Group>) {
        form.setData(
            'groups',
            current.map((item, i) => (i === index ? { ...item, ...change } : item)),
        );
    }

    function move(index: number, direction: number) {
        const next = [...current];
        const target = index + direction;
        [next[target], next[index]] = [next[index], next[target]];
        form.setData('groups', next);
    }

    return (
        <AppLayout title="Age groups">
            <Head title="Age groups" />
            <Link href={`/p/${code}/settings/property`} className="self-start text-sm underline">
                Property settings
            </Link>
            <Card className="max-w-3xl">
                <CardContent className="flex flex-col gap-4">
                    {current.map((group, index) => (
                        <div
                            key={group.id ?? `new-${index}`}
                            className="grid items-end gap-3 sm:grid-cols-[2fr_1fr_1fr_auto]"
                        >
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor={`age-name-${index}`}>Name</Label>
                                <Input
                                    id={`age-name-${index}`}
                                    value={group.label}
                                    maxLength={60}
                                    onChange={(event) => edit(index, { label: event.target.value })}
                                />
                            </div>
                            <p className="text-sm">From {index === 0 ? 0 : (current[index - 1].max_age ?? -1) + 1}</p>
                            <div className="flex flex-col gap-1.5">
                                <Label htmlFor={`age-max-${index}`}>To</Label>
                                <Input
                                    id={`age-max-${index}`}
                                    type="number"
                                    min={0}
                                    max={17}
                                    value={group.max_age ?? ''}
                                    onChange={(event) =>
                                        edit(index, {
                                            max_age: event.target.value === '' ? null : Number(event.target.value),
                                        })
                                    }
                                />
                            </div>
                            <div className="flex gap-1">
                                <Button
                                    type="button"
                                    variant="outline"
                                    size="icon-sm"
                                    aria-label="Move group up"
                                    disabled={index === 0}
                                    onClick={() => move(index, -1)}
                                >
                                    <ArrowUp aria-hidden="true" />
                                </Button>
                                <Button
                                    type="button"
                                    variant="outline"
                                    size="icon-sm"
                                    aria-label="Move group down"
                                    disabled={index === current.length - 1}
                                    onClick={() => move(index, 1)}
                                >
                                    <ArrowDown aria-hidden="true" />
                                </Button>
                                <Button
                                    type="button"
                                    variant="outline"
                                    size="icon-sm"
                                    aria-label="Remove group"
                                    onClick={() =>
                                        form.setData(
                                            'groups',
                                            current.filter((_, i) => i !== index),
                                        )
                                    }
                                >
                                    <Trash2 aria-hidden="true" />
                                </Button>
                            </div>
                        </div>
                    ))}
                    <p className="text-sm text-muted-foreground">
                        {last == null
                            ? 'All guests count as adults.'
                            : `Guests aged ${last + 1} and older count as adults.`}
                    </p>
                    {form.errors.groups && (
                        <p role="alert" className="text-sm text-destructive-foreground">
                            {form.errors.groups}
                        </p>
                    )}
                    <div className="flex flex-wrap gap-2">
                        <Button
                            type="button"
                            variant="outline"
                            disabled={current.length >= 18}
                            onClick={() => form.setData('groups', [...current, { id: null, label: '', max_age: null }])}
                        >
                            Add age group
                        </Button>
                        <Button
                            type="button"
                            loading={form.processing}
                            onClick={() =>
                                form.put(`/p/${code}/settings/age-groups`, {
                                    preserveScroll: true,
                                    onSuccess: (page) => {
                                        const saved = page.props.groups as Group[];
                                        form.setData('groups', saved);
                                        form.setDefaults('groups', saved);
                                    },
                                })
                            }
                        >
                            Save age groups
                        </Button>
                    </div>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
