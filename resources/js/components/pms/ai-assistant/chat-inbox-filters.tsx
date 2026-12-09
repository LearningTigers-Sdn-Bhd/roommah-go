import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

type Place = { value: string; label: string };

export function ChatInboxFilters({
    base,
    places,
    tab,
    place,
    from,
    to,
}: {
    base: string;
    places: Place[];
    tab: string;
    place: string;
    from: string;
    to: string;
}) {
    const options = [{ value: '', label: 'All places' }, ...places];
    return (
        <Form
            key={`${tab}:${place}:${from}:${to}`}
            action={base}
            method="get"
            className="flex flex-wrap items-end gap-3"
        >
            {({ processing }) => (
                <>
                    {tab && <input type="hidden" name="tab" value={tab} />}
                    <div className="grid gap-1.5">
                        <Label id="chat-place">Place</Label>
                        <Select name="place" defaultValue={place} items={options}>
                            <SelectTrigger aria-labelledby="chat-place" className="w-44">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectPopup>
                                {options.map((option) => (
                                    <SelectItem value={option.value} key={option.value}>
                                        {option.label}
                                    </SelectItem>
                                ))}
                            </SelectPopup>
                        </Select>
                    </div>
                    <div className="grid gap-1.5">
                        <Label htmlFor="chat-from">Last message from</Label>
                        <Input type="date" id="chat-from" name="from" defaultValue={from} />
                    </div>
                    <div className="grid gap-1.5">
                        <Label htmlFor="chat-to">Last message through</Label>
                        <Input type="date" id="chat-to" name="to" defaultValue={to} />
                    </div>
                    <Button type="submit" variant="outline" loading={processing}>
                        Apply filters
                    </Button>
                </>
            )}
        </Form>
    );
}
