import { Head, Link } from '@inertiajs/react';
import { AppLayout } from '@/layouts/app-layout';
import { buttonVariants } from '@/components/ui/button';
import { SettingsList, transportTabs, type SettingsProps } from '@/components/pms/transport/settings-list';

export default function Transportation(props: SettingsProps) {
    return (
        <AppLayout title="Transportation">
            <Head title="Transportation" />
            <div className="flex flex-col gap-4">
                <nav aria-label="Transportation settings" className="flex flex-wrap gap-2">
                    {transportTabs.map((tab) => (
                        <Link
                            key={tab.key}
                            href={props.base + '/' + tab.key}
                            aria-current={props.tab === tab.key ? 'page' : undefined}
                            className={buttonVariants({
                                size: 'sm',
                                variant: props.tab === tab.key ? 'default' : 'outline',
                            })}
                        >
                            {tab.label}
                        </Link>
                    ))}
                </nav>
                <SettingsList {...props} />
            </div>
        </AppLayout>
    );
}
