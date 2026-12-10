import { Link, usePage } from '@inertiajs/react';

import {
    ConnectionsSection,
    SendMessageExample,
    TokenPanel,
    type ConnectionRow,
} from '@/components/pms/admin/property/chat-api-parts';
import { PropertyShell } from '@/components/pms/admin/property/shell';
import type { Shell } from '@/components/pms/admin/property/types';
import type { BadgeData } from '@/types/pms';

type Props = {
    shell: Shell;
    name: string;
    keyStatus: BadgeData;
    connections: ConnectionRow[];
    storeUrl: string;
    featuresUrl: string;
    messageUrl: string;
};

export default function PropertyChatApi({ shell, keyStatus, connections, storeUrl, featuresUrl, messageUrl }: Props) {
    const flash = usePage().flash?.aiConnectionToken;
    return (
        <PropertyShell shell={shell} tab="chat">
            <p className="text-sm text-muted-foreground">
                Let n8n, WhatsApp or another tool send guest messages to this property&apos;s assistant.{' '}
                <Link href={featuresUrl} className="font-medium text-primary hover:underline">
                    AI assistant settings
                </Link>
            </p>
            {typeof flash === 'string' && <TokenPanel token={flash} />}
            <div className="grid min-w-0 items-start gap-6 xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                <ConnectionsSection connections={connections} storeUrl={storeUrl} />
                <SendMessageExample messageUrl={messageUrl} keyStatus={keyStatus} />
            </div>
        </PropertyShell>
    );
}
