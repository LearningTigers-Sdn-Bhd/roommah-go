import { Head, Link, useForm } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import type { FormEvent } from 'react';

import { type MealPeriodRow, MealPeriodRows } from '@/components/pms/meals/meal-period-rows';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableFooter, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { AppLayout } from '@/layouts/app-layout';

type Props = {
    code: string;
    mealPeriods: MealPeriodRow[];
    maxPeriods: number;
};

export default function MealPeriods({ code, mealPeriods, maxPeriods }: Props) {
    const form = useForm<{ meal_periods: MealPeriodRow[] }>({
        meal_periods: mealPeriods,
    });
    const rows = form.data.meal_periods;
    const errors = form.errors as Record<string, string | undefined>;
    const canAdd = rows.length < maxPeriods;

    function setRow(index: number, patch: Partial<MealPeriodRow>) {
        form.setData(
            'meal_periods',
            rows.map((row, position) => (position === index ? { ...row, ...patch } : row)),
        );
    }

    function addRow() {
        form.setData('meal_periods', [...rows, { id: null, name: '', starts_at: '', ends_at: '', active: true }]);
    }

    function removeRow(index: number) {
        form.setData(
            'meal_periods',
            rows.filter((_, position) => position !== index),
        );
        form.clearErrors();
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        form.put(`/p/${code}/settings/meal-periods`, {
            preserveScroll: true,
            onSuccess: (page) => {
                const saved = page.props.mealPeriods as MealPeriodRow[];
                form.setData('meal_periods', saved);
                form.setDefaults('meal_periods', saved);
            },
        });
    }

    return (
        <AppLayout title="Meal periods">
            <Head title="Meal periods" />
            <Link href={`/p/${code}/settings/property`} className="self-start text-sm underline">
                Property settings
            </Link>
            <Card className="max-w-4xl">
                <CardContent>
                    <form onSubmit={submit} className="flex flex-col gap-4">
                        <p className="text-sm text-muted-foreground">
                            When meals are served. Package inclusions and the kitchen meal count use these periods. They
                            are listed by start time after you save.
                        </p>
                        {rows.length === 0 ? (
                            <div className="flex flex-col items-start gap-3 rounded-lg border p-6">
                                <p className="font-medium">No meal periods</p>
                                <p className="text-sm text-muted-foreground">Add the first time a meal is served.</p>
                                <Button type="button" onClick={addRow}>
                                    <Plus aria-hidden="true" />
                                    Add meal period
                                </Button>
                            </div>
                        ) : (
                            <div className="overflow-auto rounded-lg border">
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead scope="col">Served</TableHead>
                                            <TableHead scope="col">Name</TableHead>
                                            <TableHead scope="col">Starts at</TableHead>
                                            <TableHead scope="col">Ends at</TableHead>
                                            <TableHead scope="col">
                                                <span className="sr-only">Actions</span>
                                            </TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        <MealPeriodRows
                                            rows={rows}
                                            errors={errors}
                                            onChange={setRow}
                                            onRemove={removeRow}
                                        />
                                    </TableBody>
                                    <TableFooter>
                                        <TableRow>
                                            <TableCell colSpan={5}>
                                                <div className="flex flex-wrap items-center justify-between gap-3">
                                                    <p className="text-sm font-normal text-muted-foreground">
                                                        Turn a period off to stop offering it. Saved periods are not
                                                        deleted.
                                                    </p>
                                                    <Button
                                                        type="button"
                                                        variant="outline"
                                                        disabled={!canAdd}
                                                        onClick={addRow}
                                                    >
                                                        <Plus aria-hidden="true" />
                                                        Add meal period
                                                    </Button>
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    </TableFooter>
                                </Table>
                            </div>
                        )}
                        {errors.meal_periods && (
                            <p role="alert" className="text-sm text-destructive">
                                {errors.meal_periods}
                            </p>
                        )}
                        <div className="flex flex-wrap gap-2">
                            <Button type="submit" loading={form.processing}>
                                Save meal periods
                            </Button>
                        </div>
                    </form>
                </CardContent>
            </Card>
        </AppLayout>
    );
}
