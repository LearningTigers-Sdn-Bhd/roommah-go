import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export type ConciergeFolio = {
    currency: string;
    folioNumber: string | null;
    invoiceNumber: string | null;
    balance: string;
    projectedTotal: string;
    isClosed: boolean;
    lines: { serviceDate: string; description: string; amount: string; state: string }[];
};

export function ConciergeFolioSummary({ folio }: { folio: ConciergeFolio }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Folio balance</CardTitle>
                <CardDescription className="tabular-nums">
                    {folio.folioNumber ? `Folio ${folio.folioNumber}` : 'Stay account'}
                    {folio.invoiceNumber ? ` · Invoice ${folio.invoiceNumber}` : ''}
                </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <div className="grid grid-cols-2 gap-3 text-sm">
                    <div className="flex flex-col gap-0.5">
                        <span className="text-xs text-muted-foreground">Balance due ({folio.currency})</span>
                        <span className="text-lg font-semibold tabular-nums">{folio.balance}</span>
                    </div>
                    <div className="flex flex-col gap-0.5">
                        <span className="text-xs text-muted-foreground">Stay total ({folio.currency})</span>
                        <span className="text-lg font-semibold tabular-nums">{folio.projectedTotal}</span>
                    </div>
                </div>
                {folio.lines.length > 0 && (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Date</TableHead>
                                <TableHead>Item</TableHead>
                                <TableHead className="text-right">Amount ({folio.currency})</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {folio.lines.map((line, idx) => (
                                <TableRow key={`${line.serviceDate}-${idx}`}>
                                    <TableCell className="tabular-nums">{line.serviceDate}</TableCell>
                                    <TableCell>{line.description}</TableCell>
                                    <TableCell className="text-right tabular-nums">{line.amount}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                )}
            </CardContent>
        </Card>
    );
}
