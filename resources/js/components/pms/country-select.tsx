import { Combobox } from '@base-ui/react/combobox';
import { Check, ChevronsUpDown } from 'lucide-react';
import { useMemo, useState } from 'react';

import { countryOptions, flag, type CountryOption } from '@/lib/countries';

// A searchable country picker: type to filter, the list opens under the field at the same width.
export function CountrySelect({
    id,
    value,
    onChange,
}: {
    id: string;
    value: string;
    onChange: (code: string) => void;
}) {
    const items = useMemo(() => countryOptions(), []);
    const selected = items.find((item) => item.value === value) ?? null;
    // The flag is drawn next to the field, not typed into it, so deleting the name leaves nothing behind.
    const [typed, setTyped] = useState(selected?.label ?? '');
    const showFlag = selected !== null && typed === selected.label;
    return (
        <Combobox.Root
            items={items}
            value={selected}
            onValueChange={(next: CountryOption | null) => next && onChange(next.value)}
            itemToStringLabel={(item: CountryOption | null) => item?.label ?? ''}
            onInputValueChange={setTyped}
            itemToStringValue={(item: CountryOption) => item.value}
        >
            <div className="relative">
                {showFlag && selected && (
                    <span
                        aria-hidden
                        className="pointer-events-none absolute top-1/2 left-3 z-10 -translate-y-1/2 text-base"
                    >
                        {flag(selected.value)}
                    </span>
                )}
                <Combobox.Input
                    id={id}
                    placeholder="Search countries"
                    className="h-10 w-full rounded-lg border border-input bg-background ps-10 pe-10 text-sm text-foreground shadow-xs/5 outline-none transition-shadow placeholder:text-muted-foreground/72 focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/24 dark:bg-input/32"
                />
                <Combobox.Trigger
                    aria-label="Show countries"
                    className="absolute top-1/2 right-2 grid size-7 -translate-y-1/2 place-items-center rounded-md text-muted-foreground hover:bg-muted"
                >
                    <ChevronsUpDown aria-hidden className="size-4" />
                </Combobox.Trigger>
            </div>
            <Combobox.Portal>
                <Combobox.Positioner align="start" sideOffset={4} className="z-[60] outline-none">
                    <Combobox.Popup className="w-(--anchor-width) origin-(--transform-origin) rounded-lg border bg-popover p-1 text-popover-foreground shadow-lg transition-[opacity,scale] duration-150 data-ending-style:scale-95 data-ending-style:opacity-0 data-starting-style:scale-95 data-starting-style:opacity-0">
                        <Combobox.Empty className="px-3 py-4 text-center text-sm text-muted-foreground empty:hidden">
                            No country matches that.
                        </Combobox.Empty>
                        <Combobox.List className="max-h-64 overflow-y-auto overscroll-contain">
                            {(item: CountryOption) => (
                                <Combobox.Item
                                    key={item.value}
                                    value={item}
                                    className="flex cursor-pointer items-center gap-2.5 rounded-md px-2.5 py-2 text-sm outline-none data-highlighted:bg-muted"
                                >
                                    <span aria-hidden>{flag(item.value)}</span>
                                    <span className="flex-1">{item.label}</span>
                                    <Combobox.ItemIndicator>
                                        <Check aria-hidden className="size-4" />
                                    </Combobox.ItemIndicator>
                                </Combobox.Item>
                            )}
                        </Combobox.List>
                    </Combobox.Popup>
                </Combobox.Positioner>
            </Combobox.Portal>
        </Combobox.Root>
    );
}
