import { Head } from '@inertiajs/react';

import { AiAssistantShell } from '@/components/pms/ai-assistant/ai-assistant-shell';
import { AiScopeSwitches } from '@/components/pms/ai-assistant/ai-scope-switches';
import type { AiAssistantStatus, AiScopeItem } from '@/components/pms/ai-assistant/types';

type Props = {
    base: string;
    settings: {
        hasKey: boolean;
        scopes: AiScopeItem[];
    };
    status: AiAssistantStatus;
};

export default function AiAssistantCapabilities({ base, settings, status }: Props) {
    return (
        <>
            <Head title="AI assistant · Capabilities" />
            <AiAssistantShell base={base} activeTab="capabilities" status={status}>
                <AiScopeSwitches base={base} kind="capability" scopes={settings.scopes} hasKey={settings.hasKey} />
            </AiAssistantShell>
        </>
    );
}
