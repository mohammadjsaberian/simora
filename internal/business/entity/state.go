package entity

import (
	"encoding/json"
	"time"
)

type DataSource string

const (
	SourceUserReported     DataSource = "USER_REPORTED"
	SourceImported         DataSource = "IMPORTED"
	SourceExternal         DataSource = "EXTERNAL"
	SourceBusinessObserved DataSource = "BUSINESS_OBSERVED"
	SourceDerived          DataSource = "DERIVED"
)

type DataQuality string

const (
	QualityExact       DataQuality = "EXACT"
	QualityApproximate DataQuality = "APPROXIMATE"
	QualityUnknown     DataQuality = "UNKNOWN"
	QualitySkipped     DataQuality = "SKIPPED"
)

type QuestionnaireMode string

const (
	QuestionnaireOnboarding     QuestionnaireMode = "ONBOARDING"
	QuestionnaireMonthlyCheckin QuestionnaireMode = "MONTHLY_CHECKIN"
	QuestionnaireDataCompletion QuestionnaireMode = "DATA_COMPLETION"
)

type QuestionnaireStatus string

const (
	QuestionnaireInProgress QuestionnaireStatus = "IN_PROGRESS"
	QuestionnaireComplete   QuestionnaireStatus = "COMPLETE"
)

type QuestionnaireSession struct {
	ID                uint64
	BusinessID        uint64
	Mode              QuestionnaireMode
	Period            string
	Status            QuestionnaireStatus
	CurrentQuestionID string
	StartedAt         time.Time
	UpdatedAt         time.Time
	CompletedAt       *time.Time
}

type QuestionnaireAnswer struct {
	SessionID  uint64
	QuestionID string
	Value      json.RawMessage
	Quality    DataQuality
	Source     DataSource
	ObservedAt time.Time
}

type BusinessBehaviorProfile struct {
	CostDrivers                []string
	CostDriversOther           *string
	CostImpactLag              string
	RepricingLag               string
	CapacityFlexibility        string
	CriticalResourceDependency string
}

type ObservationDomain string

const (
	ObservationRevenue   ObservationDomain = "REVENUE"
	ObservationCost      ObservationDomain = "COST"
	ObservationDemand    ObservationDomain = "DEMAND"
	ObservationCapacity  ObservationDomain = "CAPACITY"
	ObservationCustomer  ObservationDomain = "CUSTOMER"
	ObservationMarketing ObservationDomain = "MARKETING"
	ObservationPricing   ObservationDomain = "PRICING"
	ObservationEconomic  ObservationDomain = "ECONOMIC"
	ObservationEvent     ObservationDomain = "EVENT"
)

type BusinessObservation struct {
	ID              uint64
	BusinessID      uint64
	Domain          ObservationDomain
	Metric          string
	Period          string
	CategoryID      *uint64
	ProductID       *uint64
	Dimension       string
	AmountMinor     *int64
	ValueMilli      *int64
	Unit            string
	RateBasisPoints *int32
	TextValue       *string
	Source          DataSource
	Quality         DataQuality
	ObservedAt      time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type AggregateCoverage string

const (
	CoverageFullCategory AggregateCoverage = "FULL_CATEGORY"
	CoverageDetailOnly   AggregateCoverage = "DETAIL_ONLY"
)

type CategoryEconomics struct {
	ID                       uint64
	BusinessID               uint64
	CategoryID               uint64
	Period                   string
	AverageSellingPriceMinor *int64
	AverageDirectCostMinor   *int64
	VolumeMilli              *int64
	VolumeUnit               string
	RevenueMinor             *int64
	Coverage                 AggregateCoverage
	Source                   DataSource
	Quality                  DataQuality
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

type MonthlyUpdateState string

const (
	MonthlyDue        MonthlyUpdateState = "DUE"
	MonthlyInProgress MonthlyUpdateState = "IN_PROGRESS"
	MonthlyComplete   MonthlyUpdateState = "COMPLETE"
	MonthlyOverdue    MonthlyUpdateState = "OVERDUE"
)
