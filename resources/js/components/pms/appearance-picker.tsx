import { MonitorIcon, MoonIcon, SunIcon } from 'lucide-react';
import { useEffect, useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    followSystemMode,
    type Mode,
    saveAppearance,
    savedMode,
    savedTheme,
    type Theme,
    themes,
} from '@/lib/appearance';

const modeOptions: { value: Mode; label: string; icon: typeof SunIcon }[] = [
    { value: 'light', label: 'Light', icon: SunIcon },
    { value: 'dark', label: 'Dark', icon: MoonIcon },
    { value: 'system', label: 'System', icon: MonitorIcon },
];

export function AppearancePicker() {
    const [mode, setMode] = useState<Mode>(savedMode);
    const [theme, setTheme] = useState<Theme>(savedTheme);

    useEffect(() => followSystemMode(), []);

    function choose(nextMode: Mode, nextTheme: Theme) {
        setMode(nextMode);
        setTheme(nextTheme);
        saveAppearance(nextMode, nextTheme);
    }

    return (
        <div className="flex flex-col gap-4">
            <div className="flex flex-wrap gap-2" role="group" aria-label="Mode">
                {modeOptions.map(({ value, label, icon: Icon }) => (
                    <Button
                        key={value}
                        variant={mode === value ? 'default' : 'outline'}
                        aria-pressed={mode === value}
                        onClick={() => choose(value, theme)}
                    >
                        <Icon />
                        {label}
                    </Button>
                ))}
            </div>
            <div className="flex flex-wrap gap-2" role="group" aria-label="Colour theme">
                {themes.map((value) => (
                    <Button
                        key={value}
                        variant={theme === value ? 'default' : 'outline'}
                        aria-pressed={theme === value}
                        onClick={() => choose(mode, value)}
                        className="capitalize"
                    >
                        {value}
                    </Button>
                ))}
            </div>
        </div>
    );
}
