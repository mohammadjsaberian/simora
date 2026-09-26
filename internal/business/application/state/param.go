package state

import (
	"encoding/json"
	"time"

	"simora/internal/business/entity"
)

type QuestionnaireRequest struct {
	TenantID uint64
	Mode     entity.QuestionnaireMode
	Period   string
}

type AnswerRequest struct {
	QuestionnaireRequest
	QuestionID string
	Value      json.RawMessage
	Quality    entity.DataQuality
}

type QuestionState struct {
	Definition entity.QuestionDefinition
	Answer     *entity.QuestionnaireAnswer
}

type QuestionnaireState struct {
	Session        entity.QuestionnaireSession
	Questions      []QuestionState
	CompletedCount int
	TotalCount     int
}

type ObservationRequest struct {
	TenantID        uint64
	Domain          entity.ObservationDomain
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
	Source          entity.DataSource
	Quality         entity.DataQuality
	ObservedAt      time.Time
}

type ListObservationsRequest struct {
	TenantID uint64
	Domain   entity.ObservationDomain
	Period   string
}

type CategoryEconomicsRequest struct {
	TenantID                 uint64
	CategoryID               uint64
	Period                   string
	AverageSellingPriceMinor *int64
	AverageDirectCostMinor   *int64
	VolumeMilli              *int64
	VolumeUnit               string
	RevenueMinor             *int64
	Coverage                 entity.AggregateCoverage
	Source                   entity.DataSource
	Quality                  entity.DataQuality
}

type Snapshot struct {
	Profile           entity.Business
	Behavior          entity.BusinessBehaviorProfile
	Capabilities      []entity.BusinessCapability
	Categories        []entity.Category
	Products          []entity.Product
	CategoryEconomics []entity.CategoryEconomics
	Observations      []entity.BusinessObservation
	Quality           QualitySummary
	Monthly           MonthlySummary
	MonthlyHistory    []MonthlySummary
	GeneratedAt       time.Time
}

type QualitySummary struct {
	ProfileCompleteness int32
	FinancialBaseline   int32
	CostStructure       int32
	DemandData          int32
	EconomicContext     int32
	OverallCompleteness int32
	DataConfidence      int32
	SimulationReadiness int32
	Recommendations     []string
}

type MonthlySummary struct {
	Period             string
	Status             entity.MonthlyUpdateState
	Missing            []string
	NextRecommendation string
}
