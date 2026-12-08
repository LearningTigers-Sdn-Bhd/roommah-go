import { Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableFooter, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type ReportSection = {
    title: string;
    propertyCode?: string;
    bookingColumn?: number;
    bookingIds?: Record<string, number>;
    firstColumnLinks?: Record<string, string>;
    columns: { label: string; numeric: boolean }[];
    rows: string[][];
    totals?: string[];
    note?: string;
    emptyMessage?: string;
};

type OpenBooking = (stay: { id: number; propertyCode: string; reference: string }) => void;

export function ReportTable({ section, openBooking }: { section: ReportSection; openBooking?: OpenBooking }) {
    const { title, columns, rows, totals, note } = section;
    return (
        <Card>
            {title && (
                <CardHeader>
                    <CardTitle>{title}</CardTitle>
                </CardHeader>
            )}
            <CardContent>
                <Table>
                    <TableHeader>
                        <TableRow>
                            {columns.map((column) => (
                                <TableHead
                                    key={column.label}
                                    scope="col"
                                    className={column.numeric ? 'text-right' : undefined}
                                >
                                    {column.label}
                                </TableHead>
                            ))}
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {rows.map((row, index) => (
                            <Cells
                                key={index}
                                row={row}
                                columns={columns}
                                linked={linkBooking(section, row, openBooking)}
                                firstColumnHref={section.firstColumnLinks?.[row[0]]}
                            />
                        ))}
                        {rows.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={columns.length}>
                                    {section.emptyMessage || 'No results for these dates.'}
                                </TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                    {totals && (
                        <TableFooter>
                            <Cells row={totals} columns={columns} />
                        </TableFooter>
                    )}
                </Table>
                {note && <p className="pt-3 text-sm text-muted-foreground">{note}</p>}
            </CardContent>
        </Card>
    );
}

function linkBooking(section: ReportSection, row: string[], open?: OpenBooking) {
    const index = section.bookingColumn;
    const propertyCode = section.propertyCode;
    if (!open || index === undefined || !propertyCode) return undefined;
    const reference = row[index];
    const id = section.bookingIds?.[reference];
    if (!id) return undefined;
    return { index, open: () => open({ id, propertyCode, reference }) };
}

function Cells({
    row,
    columns,
    linked,
    firstColumnHref,
}: {
    row: string[];
    columns: ReportSection['columns'];
    firstColumnHref?: string;
    linked?: { index: number; open: () => void };
}) {
    return (
        <TableRow className="break-inside-avoid">
            {columns.map((column, i) => (
                <TableCell
                    key={column.label}
                    className={column.numeric ? 'text-right tabular-nums' : 'whitespace-normal'}
                >
                    {i === 0 && firstColumnHref ? (
                        <Link href={firstColumnHref} className="underline-offset-4 hover:underline">
                            {row[i]}
                        </Link>
                    ) : linked?.index === i ? (
                        <Button size="sm" variant="ghost" onClick={linked.open}>
                            {row[i]}
                        </Button>
                    ) : (
                        row[i] || '—'
                    )}
                </TableCell>
            ))}
        </TableRow>
    );
}
