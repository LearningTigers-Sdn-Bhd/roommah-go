import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { DepartureEditor } from './departure-editor';
import { EditorDialog } from './editor-dialog';
import { TransportAction } from './transport-action';
import type { CrewMember, Departure, Fare, Option, Vehicle } from '@/types/transport';

type Props = {
    url: string;
    rows: Departure[];
    directions: Option[];
    fares: Fare[];
    vehicles: Vehicle[];
    crew: CrewMember[];
};

export function DepartureList({ url, rows, ...options }: Props) {
    return (
        <Card>
            <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                <CardTitle>Schedule</CardTitle>
                <EditorDialog label="Add departure" sheet>
                    {(close) => <DepartureEditor url={url} {...options} close={close} />}
                </EditorDialog>
            </CardHeader>
            <CardContent>
                <Table className="tabular-nums">
                    <TableHeader>
                        <TableRow>
                            <TableHead>Direction</TableHead>
                            <TableHead>Leaves</TableHead>
                            <TableHead>Arrives</TableHead>
                            <TableHead>Pick-up</TableHead>
                            <TableHead>Status</TableHead>
                            <TableHead>
                                <span className="sr-only">Actions</span>
                            </TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {rows.map((departure) => (
                            <TableRow key={departure.id}>
                                <TableCell>
                                    {options.directions.find((item) => item.value === departure.direction)?.label}
                                </TableCell>
                                <TableCell>{departure.leaves_at}</TableCell>
                                <TableCell>{departure.arrives_at}</TableCell>
                                <TableCell>{departure.pickup_point ?? 'Use route'}</TableCell>
                                <TableCell>{departure.active ? 'Available' : 'Off'}</TableCell>
                                <TableCell>
                                    <div className="flex flex-wrap gap-2">
                                        <EditorDialog
                                            label="Edit"
                                            sheet
                                            title={'Edit ' + departure.leaves_at + ' departure'}
                                        >
                                            {(close) => (
                                                <DepartureEditor
                                                    url={url + '/' + departure.id}
                                                    departure={departure}
                                                    {...options}
                                                    close={close}
                                                />
                                            )}
                                        </EditorDialog>
                                        {departure.legs + departure.runs === 0 && (
                                            <TransportAction
                                                method="delete"
                                                url={url + '/' + departure.id}
                                                label="Delete"
                                                confirm="Delete this departure?"
                                            />
                                        )}
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))}
                        {rows.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={6}>No departures scheduled.</TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                </Table>
            </CardContent>
        </Card>
    );
}
