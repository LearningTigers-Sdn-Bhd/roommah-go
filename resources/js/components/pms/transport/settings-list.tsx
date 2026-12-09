import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { ArchiveSetting } from '@/components/pms/archive-setting';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { buttonVariants } from '@/components/ui/button';
import { EditorDialog } from './editor-dialog';
import { RouteEditor } from './route-editor';
import { SettingEditor } from './setting-editor';
import type { CrewMember, Fare, Option, RouteRow, Vehicle } from '@/types/transport';

export type SettingsTab = 'routes' | 'fares' | 'vehicles' | 'crew';
export const transportTabs: { key: SettingsTab; label: string; add: string }[] = [
    { key: 'routes', label: 'Routes', add: 'Add route' },
    { key: 'fares', label: 'Fares', add: 'Add fare' },
    { key: 'vehicles', label: 'Vehicles', add: 'Add vehicle' },
    { key: 'crew', label: 'Crew', add: 'Add crew member' },
];

export type SettingsProps = {
    tab: SettingsTab;
    base: string;
    currency: string;
    modes: Option[];
    routes?: RouteRow[];
    fares?: Fare[];
    vehicles?: Vehicle[];
    crew?: CrewMember[];
    chargeBase?: string;
};

type DisplayRow = {
    id: number;
    name: ReactNode;
    detail: string;
    additional: string | number;
    active: boolean;
    actions?: ReactNode;
    archiveName?: string;
};

export function SettingsList(props: SettingsProps) {
    const { tab, base, modes, currency } = props;
    const current = transportTabs.find((item) => item.key === tab)!;
    const url = base + '/' + tab;
    const label = (value: string) => modes.find((option) => option.value === value)?.label ?? value;
    let rows: DisplayRow[];
    let headings: [string, string];
    if (tab === 'routes') {
        headings = ['Mode · pick-up', 'Fares'];
        rows = (props.routes ?? []).map((row) => ({
            ...row,
            name: (
                <Link href={url + '/' + row.id} className="font-medium underline-offset-4 hover:underline">
                    {row.name}
                </Link>
            ),
            detail: label(row.mode) + ' · ' + row.place,
            additional: [row.per_person_fare, row.private_fare].filter(Boolean).join(' · ') || '—',
            archiveName: row.name,
            actions: (
                <Link href={url + '/' + row.id} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                    Open route
                </Link>
            ),
        }));
    } else if (tab === 'fares') {
        headings = ['Code · charged', 'Price (' + currency + ')'];
        rows = (props.fares ?? []).map((row) => ({
            ...row,
            additional: row.amount ?? '—',
            detail: row.code + ' · ' + (row.charging_unit === 'per_guest' ? 'Per guest' : 'Once per trip'),
            actions: (
                <div className="flex flex-wrap gap-2">
                    <EditorDialog label="Edit" title={'Edit ' + row.name}>
                        {(close) => (
                            <SettingEditor
                                item={{ kind: tab, row }}
                                url={url + '/' + row.id}
                                modes={modes}
                                currency={currency}
                                close={close}
                            />
                        )}
                    </EditorDialog>
                    <Link
                        href={props.chargeBase + '/' + row.id + '/add-ons'}
                        className={buttonVariants({ variant: 'outline', size: 'sm' })}
                    >
                        More settings
                    </Link>
                </div>
            ),
        }));
    } else if (tab === 'vehicles') {
        headings = ['Mode · registration', 'Seats'];
        rows = (props.vehicles ?? []).map((row) => ({
            ...row,
            additional: row.seats ?? '—',
            detail: [label(row.mode), row.registration].filter(Boolean).join(' · '),
            archiveName: row.name,
            actions: (
                <EditorDialog label="Edit" title={'Edit ' + row.name}>
                    {(close) => (
                        <SettingEditor
                            item={{ kind: tab, row }}
                            url={url + '/' + row.id}
                            modes={modes}
                            currency={currency}
                            close={close}
                        />
                    )}
                </EditorDialog>
            ),
        }));
    } else {
        headings = ['Works for', 'Phone'];
        rows = (props.crew ?? []).map((row) => ({
            ...row,
            detail: row.works_for ?? 'Own staff',
            additional: row.phone ?? '—',
            archiveName: row.name,
            actions: (
                <EditorDialog label="Edit" title={'Edit ' + row.name}>
                    {(close) => (
                        <SettingEditor
                            item={{ kind: tab, row }}
                            url={url + '/' + row.id}
                            modes={modes}
                            currency={currency}
                            close={close}
                        />
                    )}
                </EditorDialog>
            ),
        }));
    }
    return (
        <Card>
            <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-2">
                <CardTitle>{current.label}</CardTitle>
                <EditorDialog label={current.add} sheet={tab === 'routes'}>
                    {(close) =>
                        tab === 'routes' ? (
                            <RouteEditor
                                url={url}
                                modes={modes}
                                fares={props.fares ?? []}
                                vehicles={props.vehicles ?? []}
                                close={close}
                            />
                        ) : (
                            <SettingEditor
                                item={{ kind: tab }}
                                url={url}
                                modes={modes}
                                currency={currency}
                                close={close}
                            />
                        )
                    }
                </EditorDialog>
            </CardHeader>
            <CardContent>
                <Table className="tabular-nums">
                    <TableHeader>
                        <TableRow>
                            <TableHead>Name</TableHead>
                            <TableHead>{headings[0]}</TableHead>
                            <TableHead>{headings[1]}</TableHead>
                            <TableHead>Status</TableHead>
                            <TableHead>
                                <span className="sr-only">Actions</span>
                            </TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {rows.map((row) => (
                            <TableRow key={row.id}>
                                <TableCell>{row.name}</TableCell>
                                <TableCell>{row.detail}</TableCell>
                                <TableCell>{row.additional}</TableCell>
                                <TableCell>{row.active ? 'Available' : 'Off'}</TableCell>
                                <TableCell>
                                    <div className="flex flex-wrap gap-2">
                                        {row.actions}
                                        {row.archiveName && (
                                            <ArchiveSetting url={url + '/' + row.id} name={row.archiveName} />
                                        )}
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))}
                        {rows.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={5}>Nothing has been added yet.</TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                </Table>
            </CardContent>
        </Card>
    );
}
