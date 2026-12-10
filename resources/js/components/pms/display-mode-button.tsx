import { Monitor, Moon, Sun } from 'lucide-react';
import { useEffect, useState } from 'react';

import { Button } from '@/components/ui/button';
import { followSystemMode, modes, saveAppearance, savedMode, savedTheme, type Mode } from '@/lib/appearance';

const display = {
    light: { label: 'Light', icon: Sun },
    dark: { label: 'Dark', icon: Moon },
    system: { label: 'System', icon: Monitor },
};

export function DisplayModeButton() {
    const [mode, setMode] = useState<Mode>('system');

    useEffect(() => {
        setMode(savedMode());
        return followSystemMode();
    }, []);

    const next = modes[(modes.indexOf(mode) + 1) % modes.length];
    const { label, icon: Icon } = display[mode];
    const description = `Display mode: ${label}. Switch to ${display[next].label}`;

    return (
        <Button
            type="button"
            variant="ghost"
            size="lg"
            className="sm:h-10"
            aria-label={description}
            title={description}
            onClick={() => {
                saveAppearance(next, savedTheme());
                setMode(next);
            }}
        >
            <Icon aria-hidden />
            <span>{label}</span>
        </Button>
    );
}
