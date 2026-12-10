import { Autocomplete } from '@base-ui/react/autocomplete';
import { router } from '@inertiajs/react';
import { ArrowUpRight, Search } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogHeader, DialogPanel, DialogPopup, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import type { NavItem } from '@/types/pms';

export function AdminSearch({ items }: { items: NavItem[] }) {
    const [open, setOpen] = useState(false);
    const [query, setQuery] = useState('');
    const [shortcutLabel, setShortcutLabel] = useState('Ctrl K');
    const input = useRef<HTMLInputElement>(null);
    useEffect(() => {
        if (/Mac|iPhone|iPad/.test(navigator.platform)) setShortcutLabel('⌘ K');
        function shortcut(event: KeyboardEvent) {
            if (
                !(event.metaKey || event.ctrlKey) ||
                event.key.toLowerCase() !== 'k' ||
                event.repeat ||
                event.isComposing
            )
                return;
            if (document.querySelector('[role="dialog"]')) return;
            event.preventDefault();
            setOpen(true);
        }
        window.addEventListener('keydown', shortcut);
        return () => window.removeEventListener('keydown', shortcut);
    }, []);
    const term = query.trim();
    const matches = items.filter((item) => item.label.toLowerCase().includes(term.toLowerCase()));
    if (term && items.some((item) => item.href === '/admin/properties')) {
        matches.push({
            label: 'Search properties for “' + term + '”',
            href: '/admin/properties?' + new URLSearchParams({ search: term }),
        });
    }
    return (
        <Dialog
            open={open}
            onOpenChange={(next) => {
                setOpen(next);
                if (!next) setQuery('');
            }}
        >
            <DialogTrigger
                render={
                    <Button
                        variant="outline"
                        size="lg"
                        className="group h-10 shrink-0 sm:h-10 gap-2.5 rounded-lg px-3 text-sm font-normal text-muted-foreground sm:w-80 sm:justify-start"
                        aria-label="Search admin"
                    />
                }
            >
                <Search aria-hidden className="size-[18px]" />
                <span className="hidden sm:inline">Search…</span>
                <kbd className="ml-auto hidden rounded-md border bg-muted px-1.5 font-mono text-xs lg:inline">
                    {shortcutLabel}
                </kbd>
            </DialogTrigger>
            <DialogPopup initialFocus={input}>
                <DialogHeader>
                    <DialogTitle>Search admin</DialogTitle>
                </DialogHeader>
                <DialogPanel>
                    <Autocomplete.Root
                        inline
                        open
                        autoHighlight="always"
                        items={matches}
                        filter={null}
                        value={query}
                        onValueChange={setQuery}
                        itemToStringValue={(item) => item.label}
                    >
                        <Autocomplete.Input
                            ref={input}
                            render={<Input />}
                            aria-label="Find a page or property"
                            placeholder="Find a page, property name or code"
                        />
                        <Autocomplete.List aria-label="Search results" className="mt-2 grid gap-0.5">
                            {(item: NavItem) => (
                                <Autocomplete.Item
                                    key={item.href}
                                    value={item}
                                    onClick={() => {
                                        setOpen(false);
                                        setQuery('');
                                        router.visit(item.href);
                                    }}
                                    className="flex cursor-pointer items-center justify-between gap-2 rounded-md px-3 py-2 text-sm data-highlighted:bg-muted"
                                >
                                    <span className="truncate">{item.label}</span>
                                    <ArrowUpRight className="size-3.5 shrink-0 text-muted-foreground" />
                                </Autocomplete.Item>
                            )}
                        </Autocomplete.List>
                        <Autocomplete.Empty className="text-sm text-muted-foreground">
                            No matching pages.
                        </Autocomplete.Empty>
                    </Autocomplete.Root>
                </DialogPanel>
            </DialogPopup>
        </Dialog>
    );
}
