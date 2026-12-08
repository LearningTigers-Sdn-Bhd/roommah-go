import { Banknote, ReceiptText } from 'lucide-react';

import { cn } from '@/lib/utils';

export function PaymentModeCards({
    directBill,
    onDirectBillChange,
    paysCollectedTaxes,
    onPaysCollectedTaxesChange,
    disabled,
}: {
    directBill: boolean;
    onDirectBillChange: (value: boolean) => void;
    paysCollectedTaxes: boolean;
    onPaysCollectedTaxesChange: (value: boolean) => void;
    disabled?: boolean;
}) {
    return (
        <div className="grid gap-3">
            <p className="text-sm font-medium">How the company pays</p>
            <div className="grid gap-3 sm:grid-cols-2" role="radiogroup" aria-label="How the company pays">
                <button
                    type="button"
                    role="radio"
                    aria-checked={!directBill}
                    disabled={disabled}
                    onClick={() => onDirectBillChange(false)}
                    className={cn(
                        'flex items-start gap-3 rounded-lg border p-3 text-left transition-colors',
                        !directBill ? 'border-primary bg-primary/5' : 'border-border bg-background',
                        disabled && 'opacity-60',
                    )}
                >
                    <Banknote className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
                    <span className="grid gap-1">
                        <span className="text-sm font-medium">Pay at check-out</span>
                        <span className="text-xs text-muted-foreground">
                            The guest pays the bill before leaving. Nothing is owed afterwards.
                        </span>
                    </span>
                </button>
                <button
                    type="button"
                    role="radio"
                    aria-checked={directBill}
                    disabled={disabled}
                    onClick={() => onDirectBillChange(true)}
                    className={cn(
                        'flex items-start gap-3 rounded-lg border p-3 text-left transition-colors',
                        directBill ? 'border-primary bg-primary/5' : 'border-border bg-background',
                        disabled && 'opacity-60',
                    )}
                >
                    <ReceiptText className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
                    <span className="grid gap-1">
                        <span className="text-sm font-medium">Direct billing</span>
                        <span className="text-xs text-muted-foreground">
                            Stays are charged to the company account and paid within payment terms.
                        </span>
                    </span>
                </button>
            </div>
            <label className="flex items-start gap-2.5 text-sm">
                <input
                    type="checkbox"
                    className="mt-1 size-4 accent-primary"
                    checked={paysCollectedTaxes}
                    disabled={disabled}
                    onChange={(event) => onPaysCollectedTaxesChange(event.target.checked)}
                />
                <span className="grid gap-0.5">
                    <span className="font-medium">Company pays taxes collected at check-in</span>
                    <span className="text-xs text-muted-foreground">
                        Off: the guest pays check-in collected taxes (such as tourism tax), even when the company pays
                        the stay.
                    </span>
                </span>
            </label>
        </div>
    );
}
