import { BookingSelect } from '@/components/pms/stays/booking-select';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import type { EnumOption } from '@/types/pms';

export function DayUsePaymentFields({
    paymentMethods,
    errors,
}: {
    paymentMethods: EnumOption[];
    errors: Record<string, string>;
}) {
    return (
        <>
            <BookingSelect
                name="payment_method_id"
                label="Payment method"
                options={[{ value: '', label: 'Cash' }, ...paymentMethods]}
                error={errors.payment_method_id}
            />
            <Label className="grid gap-1.5">
                Payment reference
                <Input name="payment_reference" maxLength={255} />
                {errors.payment_reference && (
                    <span role="alert" className="text-sm text-destructive-foreground">
                        {errors.payment_reference}
                    </span>
                )}
            </Label>
            <p className="text-sm text-muted-foreground">Save records full payment and checks out the guest.</p>
        </>
    );
}
