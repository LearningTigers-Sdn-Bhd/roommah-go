import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableFooter, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type ReportSection = {
    title: string;
    columns: { label: string; numeric: boolean }[];
    rows: string[][];
    totals?: string[];
    note?: string;
};

export function ReportTable({ section }: { section: ReportSection }) {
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
                            <Cells key={index} row={row} columns={columns} />
                        ))}
                        {rows.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={columns.length}>No results for these dates.</TableCell>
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

function Cells({ row, columns }: { row: string[]; columns: ReportSection['columns'] }) {
    return (
        <TableRow className="break-inside-avoid">
            {columns.map((column, i) => (
                <TableCell
                    key={column.label}
                    className={column.numeric ? 'text-right tabular-nums' : 'whitespace-normal'}
                >
                    {row[i] || '—'}
                </TableCell>
            ))}
        </TableRow>
    );
}
