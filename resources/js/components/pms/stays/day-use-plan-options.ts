import type { RatePlanSummary } from '@/types/pms';

export function dayUsePlanOptions(plans: RatePlanSummary[], unitType: string, includePackages = false) {
    const linked = plans.filter((plan) => (plan.unit_type_ids ?? [plan.unit_type_id]).includes(Number(unitType)));
    const hourly = linked.filter(
        (plan) => plan.pricing_basis === 'day_use' || (includePackages && plan.fixed_nights === 0),
    );
    const entered = linked.find(
        (plan) =>
            (plan.pricing_basis === 'per_unit' || plan.pricing_basis === 'per_guest') &&
            !plan.is_complimentary &&
            (!plan.company_access || plan.company_access === 'everyone'),
    );
    return {
        entered,
        choices: [...hourly, ...(entered ? [{ ...entered, name: 'No plan · enter price' }] : [])],
    };
}
