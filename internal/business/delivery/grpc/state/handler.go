package state

import (
	"context"
	"encoding/json"
	"time"

	statev1 "simora/contract/proto/business/v1/state"
	stateapp "simora/internal/business/application/state"
	"simora/internal/business/entity"
	grpcpkg "simora/pkg/grpc"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	statev1.UnimplementedBusinessStateServiceServer
	useCase *stateapp.Service
}

func New(useCase *stateapp.Service) *Handler { return &Handler{useCase: useCase} }

func tenantID(ctx context.Context) (uint64, error) {
	id, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil || id == 0 {
		return 0, grpcpkg.Unauthenticated("authentication required")
	}
	return id, nil
}

func (h *Handler) GetQuestionnaire(ctx context.Context, req *statev1.GetQuestionnaireRequest) (*statev1.QuestionnaireResponse, error) {
	id, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.GetQuestionnaire(ctx, stateapp.QuestionnaireRequest{TenantID: id, Mode: modeFromProto(req.GetMode()), Period: req.GetPeriod()})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return questionnaireResponse(result), nil
}

func (h *Handler) PutAnswer(ctx context.Context, req *statev1.PutAnswerRequest) (*statev1.QuestionnaireResponse, error) {
	id, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.AnswerQuestion(ctx, stateapp.AnswerRequest{QuestionnaireRequest: stateapp.QuestionnaireRequest{
		TenantID: id, Mode: modeFromProto(req.GetMode()), Period: req.GetPeriod()}, QuestionID: req.GetQuestionId(),
		Value: json.RawMessage(req.GetValueJson()), Quality: qualityFromProto(req.GetQuality())})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return questionnaireResponse(result), nil
}

func (h *Handler) CompleteQuestionnaire(ctx context.Context, req *statev1.GetQuestionnaireRequest) (*statev1.QuestionnaireResponse, error) {
	id, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.CompleteQuestionnaire(ctx, stateapp.QuestionnaireRequest{TenantID: id, Mode: modeFromProto(req.GetMode()), Period: req.GetPeriod()})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return questionnaireResponse(result), nil
}

func (h *Handler) UpsertObservation(ctx context.Context, req *statev1.UpsertObservationRequest) (*statev1.ObservationResponse, error) {
	id, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	observedAt := time.Time{}
	if req.GetObservedAt() != nil {
		observedAt = req.GetObservedAt().AsTime()
	}
	result, err := h.useCase.UpsertObservation(ctx, stateapp.ObservationRequest{TenantID: id,
		Domain: entity.ObservationDomain(req.GetDomain()), Metric: req.GetMetric(), Period: req.GetPeriod(),
		CategoryID: req.CategoryId, ProductID: req.ProductId, Dimension: req.GetDimension(),
		AmountMinor: req.AmountMinor, ValueMilli: req.ValueMilli, Unit: req.GetUnit(), RateBasisPoints: req.RateBasisPoints,
		TextValue: req.TextValue, Source: entity.DataSource(req.GetSource()), Quality: qualityFromProto(req.GetQuality()), ObservedAt: observedAt})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return &statev1.ObservationResponse{Observation: observationToProto(result)}, nil
}

func (h *Handler) ListObservations(ctx context.Context, req *statev1.ListObservationsRequest) (*statev1.ListObservationsResponse, error) {
	id, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.ListObservations(ctx, stateapp.ListObservationsRequest{TenantID: id, Domain: entity.ObservationDomain(req.GetDomain()), Period: req.GetPeriod()})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	values := make([]*statev1.Observation, 0, len(result))
	for i := range result {
		values = append(values, observationToProto(&result[i]))
	}
	return &statev1.ListObservationsResponse{Observations: values}, nil
}

func (h *Handler) UpsertCategoryEconomics(ctx context.Context, req *statev1.UpsertCategoryEconomicsRequest) (*statev1.CategoryEconomicsResponse, error) {
	id, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.UpsertCategoryEconomics(ctx, stateapp.CategoryEconomicsRequest{TenantID: id, CategoryID: req.GetCategoryId(),
		Period: req.GetPeriod(), AverageSellingPriceMinor: req.AverageSellingPriceMinor,
		AverageDirectCostMinor: req.AverageDirectCostMinor, VolumeMilli: req.VolumeMilli,
		VolumeUnit: req.GetVolumeUnit(), RevenueMinor: req.RevenueMinor,
		Coverage: entity.AggregateCoverage(req.GetCoverage()), Source: entity.DataSource(req.GetSource()), Quality: qualityFromProto(req.GetQuality())})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return &statev1.CategoryEconomicsResponse{Economics: economicsToProto(result)}, nil
}

func (h *Handler) ListCategoryEconomics(ctx context.Context, req *statev1.ListCategoryEconomicsRequest) (*statev1.ListCategoryEconomicsResponse, error) {
	id, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.ListCategoryEconomics(ctx, id, req.GetPeriod())
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	values := make([]*statev1.CategoryEconomics, 0, len(result))
	for i := range result {
		values = append(values, economicsToProto(&result[i]))
	}
	return &statev1.ListCategoryEconomicsResponse{Economics: values}, nil
}

func (h *Handler) GetBusinessSnapshot(ctx context.Context, _ *emptypb.Empty) (*statev1.BusinessSnapshotResponse, error) {
	id, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.GetSnapshot(ctx, id)
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return &statev1.BusinessSnapshotResponse{Snapshot: snapshotToProto(result)}, nil
}

func (h *Handler) GetBusinessSnapshotForTenant(ctx context.Context, req *statev1.GetBusinessSnapshotForTenantRequest) (*statev1.BusinessSnapshotResponse, error) {
	if req.GetTenantId() == 0 {
		return nil, grpcpkg.InvalidArgument("tenant_id is required")
	}
	result, err := h.useCase.GetSnapshot(ctx, req.GetTenantId())
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return &statev1.BusinessSnapshotResponse{Snapshot: snapshotToProto(result)}, nil
}

func questionnaireResponse(value *stateapp.QuestionnaireState) *statev1.QuestionnaireResponse {
	questions := make([]*statev1.Question, 0, len(value.Questions))
	for _, item := range value.Questions {
		options := make([]*statev1.QuestionOption, 0, len(item.Definition.Options))
		for _, opt := range item.Definition.Options {
			options = append(options, &statev1.QuestionOption{Value: opt.Value, LabelKey: opt.LabelKey})
		}
		question := &statev1.Question{Id: item.Definition.ID, Type: questionTypeToProto(item.Definition.Type), LabelKey: item.Definition.LabelKey,
			HintKey: item.Definition.HintKey, Section: item.Definition.Section, Importance: importanceToProto(item.Definition.Importance),
			Options: options, AllowUnknown: item.Definition.AllowUnknown, AllowApproximate: item.Definition.AllowApproximate,
			MaxSelections: int32(item.Definition.MaxSelections), AllowOtherText: item.Definition.AllowOtherText}
		if item.Answer != nil {
			question.Answer = &statev1.Answer{ValueJson: string(item.Answer.Value), Quality: qualityToProto(item.Answer.Quality), Source: string(item.Answer.Source), ObservedAt: timestamppb.New(item.Answer.ObservedAt)}
		}
		questions = append(questions, question)
	}
	return &statev1.QuestionnaireResponse{Questionnaire: &statev1.Questionnaire{Id: value.Session.ID, Mode: modeToProto(value.Session.Mode),
		Period: value.Session.Period, Status: statusToProto(value.Session.Status), CurrentQuestionId: value.Session.CurrentQuestionID,
		Questions: questions, CompletedCount: int32(value.CompletedCount), TotalCount: int32(value.TotalCount)}}
}

func observationToProto(value *entity.BusinessObservation) *statev1.Observation {
	return &statev1.Observation{Id: value.ID, Domain: string(value.Domain), Metric: value.Metric, Period: value.Period,
		CategoryId: value.CategoryID, ProductId: value.ProductID, Dimension: value.Dimension,
		AmountMinor: value.AmountMinor, ValueMilli: value.ValueMilli, Unit: value.Unit, RateBasisPoints: value.RateBasisPoints,
		TextValue: value.TextValue, Source: string(value.Source), Quality: qualityToProto(value.Quality),
		ObservedAt: timestamppb.New(value.ObservedAt), CreatedAt: timestamppb.New(value.CreatedAt), UpdatedAt: timestamppb.New(value.UpdatedAt)}
}

func economicsToProto(value *entity.CategoryEconomics) *statev1.CategoryEconomics {
	return &statev1.CategoryEconomics{Id: value.ID, CategoryId: value.CategoryID, Period: value.Period,
		AverageSellingPriceMinor: value.AverageSellingPriceMinor, AverageDirectCostMinor: value.AverageDirectCostMinor,
		VolumeMilli: value.VolumeMilli, VolumeUnit: value.VolumeUnit, RevenueMinor: value.RevenueMinor,
		Coverage: string(value.Coverage), Source: string(value.Source), Quality: qualityToProto(value.Quality)}
}

func snapshotToProto(value *stateapp.Snapshot) *statev1.BusinessSnapshot {
	profile := &statev1.SnapshotProfile{Id: value.Profile.ID, Name: value.Profile.Name, BusinessType: string(value.Profile.BusinessType),
		BusinessSubtype: value.Profile.BusinessSubtype, BusinessModel: string(value.Profile.BusinessModel), Granularity: string(value.Profile.Granularity),
		Country: value.Profile.Country, Currency: value.Profile.Currency, Timezone: value.Profile.Timezone,
		Stage: value.Profile.Stage, ApproximateSize: value.Profile.ApproximateSize, SetupCompleted: value.Profile.SetupCompleted}
	capabilities := make([]string, len(value.Capabilities))
	for i := range value.Capabilities {
		capabilities[i] = string(value.Capabilities[i])
	}
	groups := make([]*statev1.OfferingGroupSnapshot, 0, len(value.Categories))
	for _, item := range value.Categories {
		groups = append(groups, &statev1.OfferingGroupSnapshot{Id: item.ID, Name: item.Name})
	}
	offerings := make([]*statev1.OfferingSnapshot, 0, len(value.Products))
	for _, item := range value.Products {
		offerings = append(offerings, &statev1.OfferingSnapshot{Id: item.ID, CategoryId: item.CategoryID, Name: item.Name, Description: item.Description, UnitPrice: item.UnitPrice, UnitCost: item.UnitCost, Status: string(item.Status)})
	}
	economics := make([]*statev1.CategoryEconomics, 0, len(value.CategoryEconomics))
	for i := range value.CategoryEconomics {
		economics = append(economics, economicsToProto(&value.CategoryEconomics[i]))
	}
	observations := make([]*statev1.Observation, 0, len(value.Observations))
	for i := range value.Observations {
		observations = append(observations, observationToProto(&value.Observations[i]))
	}
	quality := &statev1.QualitySummary{ProfileCompleteness: value.Quality.ProfileCompleteness, FinancialBaseline: value.Quality.FinancialBaseline,
		CostStructure: value.Quality.CostStructure, DemandData: value.Quality.DemandData, EconomicContext: value.Quality.EconomicContext,
		OverallCompleteness: value.Quality.OverallCompleteness, DataConfidence: value.Quality.DataConfidence,
		SimulationReadiness: value.Quality.SimulationReadiness, Recommendations: value.Quality.Recommendations}
	monthly := &statev1.MonthlySummary{Period: value.Monthly.Period, Status: string(value.Monthly.Status), Missing: value.Monthly.Missing, NextRecommendation: value.Monthly.NextRecommendation}
	monthlyHistory := make([]*statev1.MonthlySummary, 0, len(value.MonthlyHistory))
	for _, item := range value.MonthlyHistory {
		monthlyHistory = append(monthlyHistory, &statev1.MonthlySummary{Period: item.Period, Status: string(item.Status), Missing: item.Missing, NextRecommendation: item.NextRecommendation})
	}
	behavior := &statev1.BehaviorProfile{CostDrivers: append([]string(nil), value.Behavior.CostDrivers...), CostDriversOther: value.Behavior.CostDriversOther,
		CostImpactLag: value.Behavior.CostImpactLag, RepricingLag: value.Behavior.RepricingLag,
		CapacityFlexibility: value.Behavior.CapacityFlexibility, CriticalResourceDependency: value.Behavior.CriticalResourceDependency}
	return &statev1.BusinessSnapshot{Profile: profile, Capabilities: capabilities, OfferingGroups: groups, Offerings: offerings,
		CategoryEconomics: economics, Observations: observations, Quality: quality, Monthly: monthly, MonthlyHistory: monthlyHistory,
		GeneratedAt: timestamppb.New(value.GeneratedAt), AggregationSemantics: "FULL_CATEGORY_AGGREGATE_AUTHORITATIVE_PRODUCTS_DETAIL_ONLY", BehaviorProfile: behavior}
}

func modeFromProto(value statev1.QuestionnaireMode) entity.QuestionnaireMode {
	switch value {
	case statev1.QuestionnaireMode_QUESTIONNAIRE_MODE_ONBOARDING:
		return entity.QuestionnaireOnboarding
	case statev1.QuestionnaireMode_QUESTIONNAIRE_MODE_MONTHLY_CHECKIN:
		return entity.QuestionnaireMonthlyCheckin
	case statev1.QuestionnaireMode_QUESTIONNAIRE_MODE_DATA_COMPLETION:
		return entity.QuestionnaireDataCompletion
	}
	return ""
}
func modeToProto(value entity.QuestionnaireMode) statev1.QuestionnaireMode {
	switch value {
	case entity.QuestionnaireOnboarding:
		return statev1.QuestionnaireMode_QUESTIONNAIRE_MODE_ONBOARDING
	case entity.QuestionnaireMonthlyCheckin:
		return statev1.QuestionnaireMode_QUESTIONNAIRE_MODE_MONTHLY_CHECKIN
	case entity.QuestionnaireDataCompletion:
		return statev1.QuestionnaireMode_QUESTIONNAIRE_MODE_DATA_COMPLETION
	}
	return 0
}
func statusToProto(value entity.QuestionnaireStatus) statev1.QuestionnaireStatus {
	if value == entity.QuestionnaireComplete {
		return statev1.QuestionnaireStatus_QUESTIONNAIRE_STATUS_COMPLETE
	}
	return statev1.QuestionnaireStatus_QUESTIONNAIRE_STATUS_IN_PROGRESS
}
func qualityFromProto(value statev1.DataQuality) entity.DataQuality {
	switch value {
	case statev1.DataQuality_DATA_QUALITY_EXACT:
		return entity.QualityExact
	case statev1.DataQuality_DATA_QUALITY_APPROXIMATE:
		return entity.QualityApproximate
	case statev1.DataQuality_DATA_QUALITY_UNKNOWN:
		return entity.QualityUnknown
	case statev1.DataQuality_DATA_QUALITY_SKIPPED:
		return entity.QualitySkipped
	}
	return ""
}
func qualityToProto(value entity.DataQuality) statev1.DataQuality {
	switch value {
	case entity.QualityExact:
		return statev1.DataQuality_DATA_QUALITY_EXACT
	case entity.QualityApproximate:
		return statev1.DataQuality_DATA_QUALITY_APPROXIMATE
	case entity.QualityUnknown:
		return statev1.DataQuality_DATA_QUALITY_UNKNOWN
	case entity.QualitySkipped:
		return statev1.DataQuality_DATA_QUALITY_SKIPPED
	}
	return 0
}
func questionTypeToProto(value entity.QuestionType) statev1.QuestionType {
	return statev1.QuestionType(statev1.QuestionType_value["QUESTION_TYPE_"+string(value)])
}
func importanceToProto(value entity.QuestionImportance) statev1.QuestionImportance {
	return statev1.QuestionImportance(statev1.QuestionImportance_value["QUESTION_IMPORTANCE_"+string(value)])
}
