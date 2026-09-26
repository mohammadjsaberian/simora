package param

import "time"

type QuestionOption struct {
	Value    string `json:"value"`
	LabelKey string `json:"labelKey"`
}
type QuestionnaireAnswer struct {
	Value      any       `json:"value"`
	Quality    string    `json:"quality"`
	Source     string    `json:"source"`
	ObservedAt time.Time `json:"observedAt"`
}
type Question struct {
	ID               string               `json:"id"`
	Type             string               `json:"type"`
	LabelKey         string               `json:"labelKey"`
	HintKey          string               `json:"hintKey"`
	Section          string               `json:"section"`
	Importance       string               `json:"importance"`
	Options          []QuestionOption     `json:"options"`
	AllowUnknown     bool                 `json:"allowUnknown"`
	AllowApproximate bool                 `json:"allowApproximate"`
	MaxSelections    int32                `json:"maxSelections"`
	AllowOtherText   bool                 `json:"allowOtherText"`
	Answer           *QuestionnaireAnswer `json:"answer,omitempty"`
}
type Questionnaire struct {
	ID                uint64     `json:"id"`
	Mode              string     `json:"mode"`
	Period            string     `json:"period"`
	Status            string     `json:"status"`
	CurrentQuestionID string     `json:"currentQuestionId"`
	Questions         []Question `json:"questions"`
	CompletedCount    int32      `json:"completedCount"`
	TotalCount        int32      `json:"totalCount"`
}
type PutAnswerRequest struct {
	Value   any    `json:"value"`
	Quality string `json:"quality"`
}

type Observation struct {
	ID              uint64    `json:"id"`
	Domain          string    `json:"domain"`
	Metric          string    `json:"metric"`
	Period          string    `json:"period"`
	CategoryID      *uint64   `json:"categoryId,omitempty"`
	ProductID       *uint64   `json:"productId,omitempty"`
	Dimension       string    `json:"dimension"`
	AmountMinor     *int64    `json:"amountMinor,omitempty"`
	ValueMilli      *int64    `json:"valueMilli,omitempty"`
	Unit            string    `json:"unit"`
	RateBasisPoints *int32    `json:"rateBasisPoints,omitempty"`
	TextValue       *string   `json:"textValue,omitempty"`
	Source          string    `json:"source"`
	Quality         string    `json:"quality"`
	ObservedAt      time.Time `json:"observedAt"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
type ObservationRequest struct {
	Domain          string     `json:"domain"`
	Metric          string     `json:"metric"`
	Period          string     `json:"period"`
	CategoryID      *uint64    `json:"categoryId"`
	ProductID       *uint64    `json:"productId"`
	Dimension       string     `json:"dimension"`
	AmountMinor     *int64     `json:"amountMinor"`
	ValueMilli      *int64     `json:"valueMilli"`
	Unit            string     `json:"unit"`
	RateBasisPoints *int32     `json:"rateBasisPoints"`
	TextValue       *string    `json:"textValue"`
	Source          string     `json:"source"`
	Quality         string     `json:"quality"`
	ObservedAt      *time.Time `json:"observedAt"`
}

type CategoryEconomics struct {
	ID                       uint64 `json:"id"`
	CategoryID               uint64 `json:"categoryId"`
	Period                   string `json:"period"`
	AverageSellingPriceMinor *int64 `json:"averageSellingPriceMinor,omitempty"`
	AverageDirectCostMinor   *int64 `json:"averageDirectCostMinor,omitempty"`
	VolumeMilli              *int64 `json:"volumeMilli,omitempty"`
	VolumeUnit               string `json:"volumeUnit"`
	RevenueMinor             *int64 `json:"revenueMinor,omitempty"`
	Coverage                 string `json:"coverage"`
	Source                   string `json:"source"`
	Quality                  string `json:"quality"`
}
type CategoryEconomicsRequest struct {
	CategoryID               uint64 `json:"categoryId"`
	Period                   string `json:"period"`
	AverageSellingPriceMinor *int64 `json:"averageSellingPriceMinor"`
	AverageDirectCostMinor   *int64 `json:"averageDirectCostMinor"`
	VolumeMilli              *int64 `json:"volumeMilli"`
	VolumeUnit               string `json:"volumeUnit"`
	RevenueMinor             *int64 `json:"revenueMinor"`
	Coverage                 string `json:"coverage"`
	Source                   string `json:"source"`
	Quality                  string `json:"quality"`
}

type SnapshotProfile struct {
	ID              uint64  `json:"id"`
	Name            string  `json:"name"`
	BusinessType    string  `json:"businessType"`
	BusinessSubtype *string `json:"businessSubtype,omitempty"`
	BusinessModel   string  `json:"businessModel"`
	Granularity     string  `json:"granularity"`
	Country         *string `json:"country,omitempty"`
	Currency        string  `json:"currency"`
	Timezone        string  `json:"timezone"`
	Stage           *string `json:"stage,omitempty"`
	ApproximateSize *string `json:"approximateSize,omitempty"`
	SetupCompleted  bool    `json:"setupCompleted"`
}
type OfferingGroupSnapshot struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}
type OfferingSnapshot struct {
	ID          uint64  `json:"id"`
	CategoryID  uint64  `json:"categoryId"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	UnitPrice   int64   `json:"unitPrice"`
	UnitCost    int64   `json:"unitCost"`
	Status      string  `json:"status"`
}
type QualitySummary struct {
	ProfileCompleteness int32    `json:"profileCompleteness"`
	FinancialBaseline   int32    `json:"financialBaseline"`
	CostStructure       int32    `json:"costStructure"`
	DemandData          int32    `json:"demandData"`
	EconomicContext     int32    `json:"economicContext"`
	OverallCompleteness int32    `json:"overallCompleteness"`
	DataConfidence      int32    `json:"dataConfidence"`
	SimulationReadiness int32    `json:"simulationReadiness"`
	Recommendations     []string `json:"recommendations"`
}
type MonthlySummary struct {
	Period             string   `json:"period"`
	Status             string   `json:"status"`
	Missing            []string `json:"missing"`
	NextRecommendation string   `json:"nextRecommendation"`
}
type BehaviorProfile struct {
	CostDrivers                []string `json:"costDrivers"`
	CostDriversOther           *string  `json:"costDriversOther,omitempty"`
	CostImpactLag              string   `json:"costImpactLag"`
	RepricingLag               string   `json:"repricingLag"`
	CapacityFlexibility        string   `json:"capacityFlexibility"`
	CriticalResourceDependency string   `json:"criticalResourceDependency"`
}
type BusinessSnapshot struct {
	Profile              SnapshotProfile         `json:"profile"`
	BehaviorProfile      BehaviorProfile         `json:"behaviorProfile"`
	Capabilities         []string                `json:"capabilities"`
	OfferingGroups       []OfferingGroupSnapshot `json:"offeringGroups"`
	Offerings            []OfferingSnapshot      `json:"offerings"`
	CategoryEconomics    []CategoryEconomics     `json:"categoryEconomics"`
	Observations         []Observation           `json:"observations"`
	Quality              QualitySummary          `json:"quality"`
	Monthly              MonthlySummary          `json:"monthly"`
	MonthlyHistory       []MonthlySummary        `json:"monthlyHistory"`
	GeneratedAt          time.Time               `json:"generatedAt"`
	AggregationSemantics string                  `json:"aggregationSemantics"`
}
