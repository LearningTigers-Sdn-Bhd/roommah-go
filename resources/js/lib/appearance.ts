// Keep these lists in sync with the [data-theme] blocks in resources/css/app.css and the inline script in resources/views/app.html.
export const modes = ['light', 'dark', 'system'] as const;
export const themes = ['orchid', 'horizon', 'tangerine', 'peach', 'ponk', 'absinthe'] as const;

export type Mode = (typeof modes)[number];
export type Theme = (typeof themes)[number];

// shortcut: saved in localStorage per browser, not per user. Move to the user record once accounts exist (DESIGN.md section 1).
export function savedMode(): Mode {
    const value = localStorage.getItem('mode');
    return modes.includes(value as Mode) ? (value as Mode) : 'system';
}

export function savedTheme(): Theme {
    const value = localStorage.getItem('theme');
    return themes.includes(value as Theme) ? (value as Theme) : 'orchid';
}

export function applyAppearance(mode: Mode, theme: Theme) {
    const dark = mode === 'dark' || (mode === 'system' && matchMedia('(prefers-color-scheme: dark)').matches);
    const root = document.documentElement;
    root.classList.toggle('dark', dark);
    root.style.colorScheme = dark ? 'dark' : 'light';
    if (theme === 'orchid') root.removeAttribute('data-theme');
    else root.dataset.theme = theme;
}

export function saveAppearance(mode: Mode, theme: Theme) {
    localStorage.setItem('mode', mode);
    localStorage.setItem('theme', theme);
    applyAppearance(mode, theme);
}

export function followSystemMode() {
    const media = matchMedia('(prefers-color-scheme: dark)');
    const onChange = () => {
        if (savedMode() === 'system') applyAppearance('system', savedTheme());
    };
    media.addEventListener('change', onChange);
    return () => media.removeEventListener('change', onChange);
}
