package models

type BillingMode string

const (
	BillingEachPays      BillingMode = "each_pays"
	BillingMasterPays    BillingMode = "master_pays"
	BillingMasterPaysAll BillingMode = "master_pays_all"
)

func (m BillingMode) Valid() bool {
	return m == BillingEachPays || m == BillingMasterPays || m == BillingMasterPaysAll
}

func BillingModeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(BillingEachPays), Label: "Each unit pays"},
		{Value: string(BillingMasterPays), Label: "Master pays for room charges"},
		{Value: string(BillingMasterPaysAll), Label: "Master pays all charges"},
	}
}
