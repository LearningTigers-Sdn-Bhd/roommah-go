import { Form } from '@inertiajs/react';
import { Building2, Plus } from 'lucide-react';
import { useState } from 'react';

import { OwnerSetupFields, type OwnerSetup } from '@/components/pms/admin/owner-setup-fields';
import { CountrySelect } from '@/components/pms/country-select';
import { SheetBody, SheetFooter, SheetFrame, SheetSection } from '@/components/pms/sheet-frame';
import { Button } from '@/components/ui/button';
import { DialogClose } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';

export function CreatePropertySheet({
    storeUrl,
    types,
}: {
    storeUrl: string;
    types: { value: string; label: string }[];
}) {
    const [open, setOpen] = useState(false);
    const [country, setCountry] = useState('MY');
    const [type, setType] = useState('');
    const [typeMissing, setTypeMissing] = useState(false);
    const [setup, setSetup] = useState<OwnerSetup>('link');
    const typeItems = [{ value: '', label: 'Select a type' }, ...types];
    return (
        <>
            <Button size="lg" className="sm:h-10" onClick={() => setOpen(true)}>
                <Plus /> Add property
            </Button>
            <SheetFrame
                open={open}
                onOpenChange={setOpen}
                icon={Building2}
                title="Add property"
                description="Creates the property with the next code and its default settings, and can set up its owner in the same step."
            >
                <Form
                    action={storeUrl}
                    method="post"
                    className="flex min-h-0 flex-1 flex-col"
                    onBefore={() => {
                        if (type) return true;
                        setTypeMissing(true);
                        return false;
                    }}
                    transform={(data) => ({
                        name: data.name,
                        property_type: type,
                        country_code: country,
                        owner_name: data.owner_name,
                        owner_email: data.owner_email,
                        setup,
                        initial_password: setup === 'password' ? data.initial_password : '',
                        email_verified: setup === 'password' && data.email_verified === 'on',
                    })}
                >
                    {({ errors, processing }) => (
                        <>
                            <SheetBody>
                                <SheetSection title="Property">
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="prop-name">Property name</Label>
                                        <Input
                                            id="prop-name"
                                            name="name"
                                            required
                                            maxLength={200}
                                            autoFocus
                                            placeholder="Bukit Bintang Suites"
                                            className="[&_input]:sm:h-10 [&_input]:sm:leading-10"
                                        />
                                        {errors.name && <p className="text-sm text-destructive">{errors.name}</p>}
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="prop-type">Property type</Label>
                                        <Select
                                            items={typeItems}
                                            value={type}
                                            onValueChange={(next) => {
                                                setType(next ?? '');
                                                setTypeMissing(false);
                                            }}
                                        >
                                            <SelectTrigger id="prop-type" size="lg" className="sm:min-h-10">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectPopup>
                                                {types.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectPopup>
                                        </Select>
                                        {(typeMissing || errors.property_type) && (
                                            <p className="text-sm text-destructive">
                                                {errors.property_type || 'Choose a property type.'}
                                            </p>
                                        )}
                                    </div>
                                    <div className="grid gap-1.5">
                                        <Label htmlFor="prop-country">Country</Label>
                                        <CountrySelect id="prop-country" value={country} onChange={setCountry} />
                                        <p className="text-xs text-muted-foreground">
                                            The owner confirms the currency and time zone in the setup wizard for any
                                            country other than Malaysia.
                                        </p>
                                        {errors.country_code && (
                                            <p className="text-sm text-destructive">{errors.country_code}</p>
                                        )}
                                    </div>
                                </SheetSection>
                                <SheetSection
                                    title="Owner"
                                    note="Leave the name and email empty to invite the owner later from Manage."
                                >
                                    <OwnerSetupFields setup={setup} onSetup={setSetup} errors={errors} />
                                </SheetSection>
                            </SheetBody>
                            <SheetFooter>
                                <DialogClose render={<Button variant="outline" size="lg" type="button" />}>
                                    Cancel
                                </DialogClose>
                                <Button type="submit" size="lg" loading={processing}>
                                    Create property
                                </Button>
                            </SheetFooter>
                        </>
                    )}
                </Form>
            </SheetFrame>
        </>
    );
}
