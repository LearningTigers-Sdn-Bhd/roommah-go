import { Form, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';

export type RatePlanActionTarget = {
    id: number;
    pricing_basis: string;
    package_unit?: string | null;
    active: boolean;
    archived_at: string | null;
    parent_rate_plan_id: number | null;
};

export function RatePlanActions<T extends RatePlanActionTarget>({
    plan,
    dayUseValue,
    packageValue,
    listUrl,
    hasFollowerTypes,
    onEditDayUse,
    onEditPackage,
    onCreateDerived,
}: {
    plan: T;
    dayUseValue: string;
    packageValue: string;
    listUrl: string;
    hasFollowerTypes: boolean;
    onEditDayUse: (plan: T, pricing?: boolean) => void;
    onEditPackage: (plan: T) => void;
    onCreateDerived: (plan: T) => void;
}) {
    if (!plan.active || plan.archived_at) {
        return (
            <Form action={`${listUrl}/${plan.id}/archives`} method="delete">
                {({ errors }) => (
                    <>
                        <Button type="submit" size="sm" variant="ghost">
                            Restore
                        </Button>
                        {errors.plan && (
                            <p role="alert" className="text-sm text-destructive-foreground">
                                {errors.plan}
                            </p>
                        )}
                    </>
                )}
            </Form>
        );
    }

    if (plan.pricing_basis === dayUseValue) {
        return (
            <div className="flex flex-wrap gap-1">
                <Button size="sm" variant="ghost" onClick={() => onEditDayUse(plan)}>
                    Details
                </Button>
                <Button size="sm" variant="ghost" onClick={() => onEditDayUse(plan, true)}>
                    Hour prices
                </Button>
                <Link
                    href={`${listUrl}/${plan.id}/inclusions`}
                    className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                >
                    Inclusions
                </Link>
            </div>
        );
    }

    const isPkg = plan.pricing_basis === packageValue;
    const usesChildren =
        !plan.parent_rate_plan_id &&
        (plan.pricing_basis === 'per_guest' || (isPkg && plan.package_unit === 'per_guest'));

    return (
        <div className="flex flex-wrap gap-1">
            {isPkg && (
                <>
                    <Button size="sm" variant="ghost" onClick={() => onEditPackage(plan)}>
                        Details
                    </Button>
                    <Link
                        href={`${listUrl}/${plan.id}/package-pricing`}
                        className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                    >
                        Package pricing
                    </Link>
                    <Link
                        href={`${listUrl}/${plan.id}/activities`}
                        className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                    >
                        Activities
                    </Link>
                    <Link
                        href={`${listUrl}/${plan.id}/itinerary`}
                        className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                    >
                        Itinerary
                    </Link>
                </>
            )}
            <Link
                href={`${listUrl}/${plan.id}/inclusions`}
                className={buttonVariants({ size: 'sm', variant: 'ghost' })}
            >
                Inclusions
            </Link>
            <Link
                href={`${listUrl}/${plan.id}/derivation`}
                className={buttonVariants({ size: 'sm', variant: 'ghost' })}
            >
                Pricing
            </Link>
            <Link href={`${listUrl}/${plan.id}/companies`} className={buttonVariants({ size: 'sm', variant: 'ghost' })}>
                Companies
            </Link>
            {usesChildren && (
                <Link
                    href={`${listUrl}/${plan.id}/child-prices`}
                    className={buttonVariants({ size: 'sm', variant: 'ghost' })}
                >
                    Child prices
                </Link>
            )}
            {hasFollowerTypes && (
                <Button size="sm" variant="ghost" onClick={() => onCreateDerived(plan)}>
                    Create derived plan
                </Button>
            )}
        </div>
    );
}
