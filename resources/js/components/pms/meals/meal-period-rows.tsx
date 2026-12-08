import { Trash2 } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { TableCell, TableRow } from '@/components/ui/table';

export type MealPeriodRow = {
    id: number | null;
    name: string;
    starts_at: string;
    ends_at: string;
    active: boolean;
};

type Props = {
    rows: MealPeriodRow[];
    errors: Record<string, string | undefined>;
    onChange: (index: number, patch: Partial<MealPeriodRow>) => void;
    onRemove: (index: number) => void;
};

export function MealPeriodRows({ rows, errors, onChange, onRemove }: Props) {
    return (
        <>
            {rows.map((row, index) => (
                <TableRow key={row.id ?? `new-${index}`}>
                    <TableCell className="align-top">
                        <div className="flex h-9 items-center">
                            <input
                                type="checkbox"
                                checked={row.active}
                                aria-label={`Make ${row.name || `period ${index + 1}`} ${row.active ? 'not served' : 'served'}`}
                                onChange={(event) => onChange(index, { active: event.target.checked })}
                            />
                        </div>
                    </TableCell>
                    <TableCell className="align-top">
                        <div className="flex flex-col gap-1">
                            <Input
                                aria-label={`Name of meal period ${index + 1}`}
                                placeholder="e.g. Hi-tea"
                                maxLength={100}
                                value={row.name}
                                onChange={(event) => onChange(index, { name: event.target.value })}
                                aria-invalid={!!errors[`meal_periods.${index}.name`]}
                            />
                            {errors[`meal_periods.${index}.name`] && (
                                <p role="alert" className="text-xs text-destructive">
                                    {errors[`meal_periods.${index}.name`]}
                                </p>
                            )}
                            {errors[`meal_periods.${index}.id`] && (
                                <p role="alert" className="text-xs text-destructive">
                                    {errors[`meal_periods.${index}.id`]}
                                </p>
                            )}
                        </div>
                    </TableCell>
                    <TableCell className="align-top">
                        <div className="flex flex-col gap-1">
                            <Input
                                aria-label={`Start time of meal period ${index + 1}`}
                                type="time"
                                className="w-32 tabular-nums"
                                value={row.starts_at}
                                onChange={(event) => onChange(index, { starts_at: event.target.value })}
                                aria-invalid={!!errors[`meal_periods.${index}.starts_at`]}
                            />
                            {errors[`meal_periods.${index}.starts_at`] && (
                                <p role="alert" className="text-xs text-destructive">
                                    {errors[`meal_periods.${index}.starts_at`]}
                                </p>
                            )}
                        </div>
                    </TableCell>
                    <TableCell className="align-top">
                        <div className="flex flex-col gap-1">
                            <Input
                                aria-label={`End time of meal period ${index + 1}`}
                                type="time"
                                className="w-32 tabular-nums"
                                value={row.ends_at}
                                onChange={(event) => onChange(index, { ends_at: event.target.value })}
                                aria-invalid={!!errors[`meal_periods.${index}.ends_at`]}
                            />
                            {errors[`meal_periods.${index}.ends_at`] && (
                                <p role="alert" className="text-xs text-destructive">
                                    {errors[`meal_periods.${index}.ends_at`]}
                                </p>
                            )}
                        </div>
                    </TableCell>
                    <TableCell className="align-top">
                        <div className="flex justify-end">
                            {row.id === null && (
                                <Button
                                    type="button"
                                    variant="ghost"
                                    size="icon-sm"
                                    aria-label={`Remove ${row.name || `meal period ${index + 1}`}`}
                                    onClick={() => onRemove(index)}
                                >
                                    <Trash2 aria-hidden="true" />
                                </Button>
                            )}
                        </div>
                    </TableCell>
                </TableRow>
            ))}
        </>
    );
}
