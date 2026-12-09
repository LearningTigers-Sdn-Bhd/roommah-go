package models

type RunJobType string

const (
	JobDiesel      RunJobType = "diesel"
	JobLinen       RunJobType = "linen"
	JobSupplies    RunJobType = "supplies"
	JobStaff       RunJobType = "staff"
	JobMaintenance RunJobType = "maintenance"
	JobOther       RunJobType = "other"
)

func RunJobTypes() []RunJobType {
	return []RunJobType{JobDiesel, JobLinen, JobSupplies, JobStaff, JobMaintenance, JobOther}
}

func (j RunJobType) Valid() bool {
	for _, t := range RunJobTypes() {
		if t == j {
			return true
		}
	}
	return false
}

func (j RunJobType) NeedsNote() bool { return j == JobOther }

func (j RunJobType) Label() string {
	switch j {
	case JobDiesel:
		return "Diesel"
	case JobLinen:
		return "Linen"
	case JobSupplies:
		return "Supplies"
	case JobStaff:
		return "Staff"
	case JobMaintenance:
		return "Maintenance"
	default:
		return "Other"
	}
}

func RunJobTypeOptions() []EnumOption {
	out := []EnumOption{}
	for _, t := range RunJobTypes() {
		out = append(out, EnumOption{Value: string(t), Label: t.Label()})
	}
	return out
}
