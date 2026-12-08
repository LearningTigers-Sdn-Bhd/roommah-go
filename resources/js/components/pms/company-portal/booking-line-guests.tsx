import { Input } from '@/components/ui/input';
import { Select, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { EnumOption } from '@/types/pms';

export type Guest = { name: string; email: string; nationality_code: string; id_type?: string; id_number?: string };
export function BookingLineGuests({
    guests,
    identityTypes,
    onChange,
}: {
    guests: Guest[];
    identityTypes: EnumOption[];
    onChange: (guests: Guest[]) => void;
}) {
    return guests.map((guest, index) => (
        <fieldset key={index} className="grid gap-3 sm:grid-cols-3">
            <legend className="mb-2 text-sm font-medium">Unit {index + 1} lead guest</legend>
            {(['name', 'email', 'nationality_code'] as const).map((field) => (
                <label key={field} className="flex flex-col gap-1 text-sm">
                    {
                        {
                            name: 'Full name',
                            email: 'Email',
                            nationality_code: 'Nationality (country code)',
                        }[field]
                    }
                    <Input
                        value={guest[field]}
                        type={field === 'email' ? 'email' : 'text'}
                        required={field === 'name'}
                        maxLength={field === 'nationality_code' ? 2 : 200}
                        onChange={(e) => {
                            onChange(
                                guests.map((item, i) => (i === index ? { ...item, [field]: e.target.value } : item)),
                            );
                        }}
                    />
                </label>
            ))}
            <div className="flex flex-col gap-1 text-sm">
                <span>ID document type</span>
                <Select
                    name={`guest-${index}-id-type`}
                    items={identityTypes}
                    value={guest.id_type ?? null}
                    onValueChange={(value) =>
                        onChange(guests.map((item, i) => (i === index ? { ...item, id_type: value ?? '' } : item)))
                    }
                >
                    <SelectTrigger aria-label={`Guest ${index + 1} ID document type`}>
                        <SelectValue placeholder="Choose a type" />
                    </SelectTrigger>
                    <SelectPopup>
                        {identityTypes.map((item) => (
                            <SelectItem key={item.value} value={item.value}>
                                {item.label}
                            </SelectItem>
                        ))}
                    </SelectPopup>
                </Select>
            </div>
            <label className="flex flex-col gap-1 text-sm">
                ID number
                <Input
                    maxLength={80}
                    autoComplete="off"
                    value={guest.id_number ?? ''}
                    onChange={(e) =>
                        onChange(guests.map((item, i) => (i === index ? { ...item, id_number: e.target.value } : item)))
                    }
                />
            </label>
        </fieldset>
    ));
}
