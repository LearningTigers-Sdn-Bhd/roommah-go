import { Head, Link, router } from '@inertiajs/react';

import { AiAssistantShell } from '@/components/pms/ai-assistant/ai-assistant-shell';
import { UsageFigure, UsageTable, formatLanguageName } from '@/components/pms/ai-assistant/ai-usage-tables';
import type { AiAssistantStatus, AiUsageReport } from '@/components/pms/ai-assistant/types';
import { StatusBadge } from '@/components/pms/status-badge';
import { Input } from '@/components/ui/input';
import { TableCell, TableFooter, TableRow } from '@/components/ui/table';

type Props = {
    base: string;
    settings: AiUsageReport;
    status: AiAssistantStatus;
};

export default function AiAssistantUsage({ base, settings, status }: Props) {
    return (
        <>
            <Head title="AI assistant · Usage" />
            <AiAssistantShell base={base} activeTab="usage" status={status}>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div className="flex flex-col gap-1">
                            <h2 className="text-lg font-semibold">Usage</h2>
                            <p className="text-sm text-muted-foreground">
                                Estimate from tokens. Your OpenAI bill shows the exact amount.
                            </p>
                        </div>
                        <Input
                            type="month"
                            aria-label="Month"
                            className="w-auto tabular-nums"
                            value={settings.month}
                            max={settings.thisMonth}
                            onChange={(event) => {
                                if (event.target.value !== '') {
                                    router.get(
                                        `${base}/usage`,
                                        { month: event.target.value },
                                        { preserveScroll: true, replace: true },
                                    );
                                }
                            }}
                        />
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                        <UsageFigure label="Spent (USD)">{settings.spentUsd}</UsageFigure>
                        <UsageFigure label="Cap used">
                            {settings.capPercent === null ? 'No cap' : `${settings.capPercent}%`}
                        </UsageFigure>
                        <UsageFigure label="Replies">{settings.turns}</UsageFigure>
                        <UsageFigure label="Chats">{settings.threads}</UsageFigure>
                    </div>

                    <div className="grid gap-6 xl:grid-cols-2">
                        <UsageTable
                            title="By place"
                            description="Where people chat with the assistant."
                            headings={[
                                { label: 'Place' },
                                { label: 'Replies', numeric: true },
                                { label: 'Spent (USD)', numeric: true },
                            ]}
                            empty={settings.places.length === 0}
                        >
                            {settings.places.map((row) => (
                                <TableRow key={row.label}>
                                    <TableCell>{row.label}</TableCell>
                                    <TableCell className="text-right tabular-nums">{row.turns}</TableCell>
                                    <TableCell className="text-right tabular-nums">{row.spentUsd}</TableCell>
                                </TableRow>
                            ))}
                        </UsageTable>

                        <UsageTable
                            title="By language"
                            description="The language of each chat's browser."
                            headings={[{ label: 'Language' }, { label: 'Chats', numeric: true }]}
                            empty={settings.languages.length === 0}
                        >
                            {settings.languages.map((row) => (
                                <TableRow key={row.language ?? 'unknown'}>
                                    <TableCell>{formatLanguageName(row.language)}</TableCell>
                                    <TableCell className="text-right tabular-nums">{row.threads}</TableCell>
                                </TableRow>
                            ))}
                        </UsageTable>

                        <UsageTable
                            title="Outcomes"
                            description="How each reply ended."
                            headings={[{ label: 'Outcome' }, { label: 'Replies', numeric: true }]}
                            empty={settings.turns === 0}
                        >
                            {settings.outcomes.map((row) => (
                                <TableRow key={row.outcome.value}>
                                    <TableCell>
                                        <StatusBadge badge={row.outcome} />
                                    </TableCell>
                                    <TableCell className="text-right tabular-nums">{row.turns}</TableCell>
                                </TableRow>
                            ))}
                        </UsageTable>

                        <UsageTable
                            title="Tools"
                            description="What the assistant looked up or did, and how often it failed."
                            headings={[
                                { label: 'Tool' },
                                { label: 'Runs', numeric: true },
                                { label: 'Failed', numeric: true },
                            ]}
                            empty={settings.tools.length === 0}
                        >
                            {settings.tools.map((row) => (
                                <TableRow key={row.label}>
                                    <TableCell>{row.label}</TableCell>
                                    <TableCell className="text-right tabular-nums">{row.runs}</TableCell>
                                    <TableCell className="text-right tabular-nums">{row.failures}</TableCell>
                                </TableRow>
                            ))}
                        </UsageTable>
                    </div>

                    <UsageTable
                        title="Bookings"
                        description="Bookings made from a quote link the assistant sent."
                        headings={[
                            { label: 'Booking' },
                            { label: 'Status' },
                            { label: 'Booked on' },
                            { label: `Unit total (${settings.currency})`, numeric: true },
                        ]}
                        empty={settings.bookings.length === 0}
                        footer={
                            <TableFooter>
                                <TableRow>
                                    <TableCell colSpan={3}>Total</TableCell>
                                    <TableCell className="text-right font-medium tabular-nums">
                                        {settings.bookedUnitTotal}
                                    </TableCell>
                                </TableRow>
                            </TableFooter>
                        }
                    >
                        {settings.bookings.map((row) => (
                            <TableRow key={row.id}>
                                <TableCell>
                                    <Link href={row.url} className="font-medium underline">
                                        {row.reference}
                                    </Link>
                                </TableCell>
                                <TableCell>
                                    <StatusBadge badge={row.status} />
                                </TableCell>
                                <TableCell className="tabular-nums">{row.bookedAt}</TableCell>
                                <TableCell className="text-right tabular-nums">{row.unitTotal}</TableCell>
                            </TableRow>
                        ))}
                    </UsageTable>
                </div>
            </AiAssistantShell>
        </>
    );
}
