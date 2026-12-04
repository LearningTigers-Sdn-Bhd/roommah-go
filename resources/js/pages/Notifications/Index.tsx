import { Form, Head, Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { AppLayout } from '@/layouts/app-layout';

type NotificationItem = {
    id: number;
    notificationType: string;
    title: string;
    body: string;
    actionUrl: string;
    readAt: string | null;
    createdAt: string;
};

type Props = {
    notifications: NotificationItem[];
    unreadCount: number;
    baseUrl: string;
};

export default function NotificationsIndex({ notifications, unreadCount, baseUrl }: Props) {
    return (
        <AppLayout
            title="Notifications"
            actions={
                <>
                    <Link
                        href={`${baseUrl}/settings/notifications`}
                        className={buttonVariants({ size: 'sm', variant: 'outline' })}
                    >
                        Preferences
                    </Link>
                    {unreadCount > 0 && (
                        <Form action={`${baseUrl}/notifications/read-all`} method="post">
                            {({ processing }) => (
                                <Button type="submit" size="sm" variant="outline" loading={processing}>
                                    Mark all read
                                </Button>
                            )}
                        </Form>
                    )}
                </>
            }
        >
            <Head title="Notifications" />

            <Card>
                <CardHeader className="flex flex-row items-center justify-between gap-2">
                    <div>
                        <CardTitle>Inbox</CardTitle>
                        <CardDescription>Operational updates for your role on this property.</CardDescription>
                    </div>
                    <Badge variant="outline" className="tabular-nums">
                        {unreadCount} unread
                    </Badge>
                </CardHeader>
                <CardContent>
                    {notifications.length === 0 ? (
                        <p className="py-8 text-center text-sm text-muted-foreground">
                            No notifications yet. Events such as new bookings and assigned turnovers appear here.
                        </p>
                    ) : (
                        <div className="divide-y">
                            {notifications.map((n) => (
                                <div key={n.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                                    <div className="flex min-w-0 flex-col gap-1">
                                        <div className="flex items-center gap-2">
                                            <span className="font-medium">{n.title}</span>
                                            {!n.readAt && <Badge variant="default">Unread</Badge>}
                                        </div>
                                        <p className="text-sm text-muted-foreground">{n.body}</p>
                                        <span className="text-xs text-muted-foreground tabular-nums">
                                            {n.createdAt}
                                        </span>
                                    </div>
                                    <div className="flex items-center gap-2">
                                        <Link
                                            href={n.actionUrl}
                                            className={buttonVariants({ size: 'sm', variant: 'outline' })}
                                        >
                                            Open
                                        </Link>
                                        {!n.readAt && (
                                            <Form action={`${baseUrl}/notifications/${n.id}/read`} method="post">
                                                {({ processing }) => (
                                                    <Button
                                                        type="submit"
                                                        size="sm"
                                                        variant="ghost"
                                                        loading={processing}
                                                    >
                                                        Mark read
                                                    </Button>
                                                )}
                                            </Form>
                                        )}
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </CardContent>
            </Card>
        </AppLayout>
    );
}
