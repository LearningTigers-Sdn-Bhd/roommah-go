import { CompanyCreditTab } from '@/components/pms/city-ledger/company-credit-tab';
import { CompanyDetailsTab } from '@/components/pms/city-ledger/company-details-tab';
import { CompanyLayout } from '@/components/pms/city-ledger/company-layout';
import { CompanyRatesTab, type CompanyRate } from '@/components/pms/city-ledger/company-rates-tab';
import type { AgentPaymentDefaults, CompanyDetail, CompanyUrls, EnumOption } from '@/components/pms/city-ledger/types';

type Props = {
    tab: 'details' | 'credit' | 'rates';
    company: CompanyDetail;
    types?: EnumOption[];
    markets?: EnumOption[];
    countries?: EnumOption[];
    rates?: CompanyRate[];
    agentPaymentDefaults?: AgentPaymentDefaults | null;
    canManage: boolean;
    currency: string;
    urls: CompanyUrls;
};

export default function CompanyShow({
    tab,
    company,
    types = [],
    markets = [],
    countries = [],
    rates = [],
    agentPaymentDefaults = null,
    canManage,
    currency,
    urls,
}: Props) {
    return (
        <CompanyLayout tab={tab} company={company} canManage={canManage} urls={urls}>
            {tab === 'details' && (
                <CompanyDetailsTab
                    company={company}
                    types={types}
                    markets={markets}
                    countries={countries}
                    canManage={canManage}
                    urls={urls}
                />
            )}
            {tab === 'credit' && (
                <CompanyCreditTab
                    company={company}
                    agentPaymentDefaults={agentPaymentDefaults}
                    canManage={canManage}
                    currency={currency}
                    urls={urls}
                />
            )}
            {tab === 'rates' && <CompanyRatesTab market={company.marketLabel} rates={rates} />}
        </CompanyLayout>
    );
}
