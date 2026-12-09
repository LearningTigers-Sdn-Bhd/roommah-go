import type { ReactNode } from 'react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

const languageDisplay =
    typeof Intl !== 'undefined' && typeof Intl.DisplayNames !== 'undefined'
        ? new Intl.DisplayNames(['en'], { type: 'language' })
        : null;

export function formatLanguageName(code: string | null): string {
    if (!code) {
        return 'Not known';
    }
    try {
        return languageDisplay?.of(code) ?? code.toUpperCase();
    } catch {
        return code.toUpperCase();
    }
}

export function UsageFigure({ label, children }: { label: string; children: ReactNode }) {
    return (
        <Card>
            <CardHeader className="pb-2">
                <CardDescription>{label}</CardDescription>
            </CardHeader>
            <CardContent className="text-2xl font-semibold tabular-nums">{children}</CardContent>
        </Card>
    );
}

export function UsageTable({
    title,
    description,
    headings,
    empty,
    children,
    footer,
}: {
    title: string;
    description: string;
    headings: { label: string; numeric?: boolean }[];
    empty: boolean;
    children: ReactNode;
    footer?: ReactNode;
}) {
    return (
        <Card>
            <CardHeader>
                <CardTitle className="text-base">{title}</CardTitle>
                <CardDescription>{description}</CardDescription>
            </CardHeader>
            <CardContent>
                <div className="overflow-x-auto rounded-lg border">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                {headings.map((heading) => (
                                    <TableHead
                                        key={heading.label}
                                        className={heading.numeric ? 'text-right' : undefined}
                                    >
                                        {heading.label}
                                    </TableHead>
                                ))}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {empty ? (
                                <TableRow>
                                    <TableCell colSpan={headings.length} className="text-center text-muted-foreground">
                                        Nothing this month.
                                    </TableCell>
                                </TableRow>
                            ) : (
                                children
                            )}
                        </TableBody>
                        {!empty && footer}
                    </Table>
                </div>
            </CardContent>
        </Card>
    );
}
