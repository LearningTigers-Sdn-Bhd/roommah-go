import '../css/app.css';
import '../css/marketing.css';
import { createInertiaApp } from '@inertiajs/react';
import type { ReactNode } from 'react';

function AuthAppearance({ children }: { children: ReactNode }) {
    return <div className="brand-paper min-h-dvh bg-background text-foreground">{children}</div>;
}

void createInertiaApp({
    serverHead: true,
    layout: (name) => (name.startsWith('Auth/') ? AuthAppearance : undefined),
    progress: {
        color: '#F53003',
    },
});
