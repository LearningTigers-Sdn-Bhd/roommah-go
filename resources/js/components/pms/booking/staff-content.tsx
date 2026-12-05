import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

import { BookingChoice, BookingFormErrors, type Choice } from './staff-fields';

export type BookingContent = {
    id: number;
    kind: string;
    name: string;
    description: string;
    url: string;
    active: boolean;
};

export function BookingContentSettings({
    base,
    content,
    choices,
}: {
    base: string;
    content: BookingContent[];
    choices: Choice[];
}) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Amenities and nearby places</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-6">
                {content.map((item) => (
                    <ContentForm key={item.id} base={base} choices={choices} item={item} />
                ))}
                <ContentForm base={base} choices={choices} />
            </CardContent>
        </Card>
    );
}

function ContentForm({ base, item, choices }: { base: string; item?: BookingContent; choices: Choice[] }) {
    const id = `content-${item?.id ?? 'new'}`;
    const action = `${base}/content${item ? `/${item.id}` : ''}`;
    return (
        <Form
            action={action}
            method={item ? 'put' : 'post'}
            className="grid gap-3 rounded-lg border p-4"
            transform={(data) => ({ ...data, active: data.active === 'on' })}
        >
            {({ errors, processing }) => (
                <>
                    <BookingChoice
                        id={`${id}-kind`}
                        name="kind"
                        label="Type"
                        value={item?.kind ?? choices[0]?.value}
                        choices={choices}
                    />
                    <div className="grid gap-1">
                        <Label htmlFor={`${id}-name`}>Name</Label>
                        <Input id={`${id}-name`} name="name" defaultValue={item?.name} maxLength={120} required />
                    </div>
                    <div className="grid gap-1">
                        <Label htmlFor={`${id}-description`}>Description</Label>
                        <Input
                            id={`${id}-description`}
                            name="description"
                            defaultValue={item?.description}
                            maxLength={500}
                        />
                    </div>
                    <div className="grid gap-1">
                        <Label htmlFor={`${id}-url`}>Link</Label>
                        <Input id={`${id}-url`} name="url" type="url" defaultValue={item?.url} />
                    </div>
                    <Label className="flex items-center gap-2">
                        <input type="checkbox" name="active" defaultChecked={item?.active ?? true} /> Show on booking
                        website
                    </Label>
                    <BookingFormErrors errors={errors} />
                    <div>
                        <Button type="submit" loading={processing}>
                            {item ? 'Save entry' : 'Add entry'}
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
