import { Head, Link } from '@inertiajs/react';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type Report = { key: string; title: string; category: string };

const legal: Report[] = [
    { key: 'police', title: 'Police / guest register', category: 'Legal' },
    { key: 'non-national-guests', title: 'Non-national guests', category: 'Legal' },
    { key: 'tourism-tax', title: 'Tourism tax', category: 'Legal' },
];

export default function ReportsIndex({ catalog, baseUrl }: { catalog: Report[]; baseUrl: string }) {
    const reports = [...catalog, ...legal];
    const categories = [...new Set(reports.map((report) => report.category))];
    return (
        <AppLayout title="Reports">
            <Head title="Reports" />
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {categories.map((category) => (
                    <Card key={category}>
                        <CardHeader>
                            <CardTitle>{category}</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <ul className="flex flex-col gap-3">
                                {reports
                                    .filter((report) => report.category === category)
                                    .map((report) => (
                                        <li key={report.key}>
                                            <Link
                                                href={`${baseUrl}/${report.key}`}
                                                className="underline-offset-4 hover:underline"
                                            >
                                                {report.title}
                                            </Link>
                                        </li>
                                    ))}
                            </ul>
                        </CardContent>
                    </Card>
                ))}
            </div>
        </AppLayout>
    );
}
