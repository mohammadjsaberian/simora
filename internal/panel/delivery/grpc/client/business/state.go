package business

import (
	"context"
	"encoding/json"
	"time"

	statev1 "simora/contract/proto/business/v1/state"
	"simora/internal/panel/param"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (c *Client) GetQuestionnaire(ctx context.Context, mode, period string) (param.Questionnaire, error) {
	resp, err := c.stateClient.GetQuestionnaire(ctx, &statev1.GetQuestionnaireRequest{Mode: modeToProto(mode), Period: period})
	if err != nil {
		return param.Questionnaire{}, err
	}
	return questionnaireFromProto(resp.GetQuestionnaire()), nil
}
func (c *Client) PutAnswer(ctx context.Context, mode, period, questionID string, req param.PutAnswerRequest) (param.Questionnaire, error) {
	value, err := json.Marshal(req.Value)
	if err != nil {
		return param.Questionnaire{}, err
	}
	resp, err := c.stateClient.PutAnswer(ctx, &statev1.PutAnswerRequest{Mode: modeToProto(mode), Period: period, QuestionId: questionID, ValueJson: string(value), Quality: qualityToProto(req.Quality)})
	if err != nil {
		return param.Questionnaire{}, err
	}
	return questionnaireFromProto(resp.GetQuestionnaire()), nil
}
func (c *Client) CompleteQuestionnaire(ctx context.Context, mode, period string) (param.Questionnaire, error) {
	resp, err := c.stateClient.CompleteQuestionnaire(ctx, &statev1.GetQuestionnaireRequest{Mode: modeToProto(mode), Period: period})
	if err != nil {
		return param.Questionnaire{}, err
	}
	return questionnaireFromProto(resp.GetQuestionnaire()), nil
}
func (c *Client) UpsertObservation(ctx context.Context, req param.ObservationRequest) (param.Observation, error) {
	var observed *timestamppb.Timestamp
	if req.ObservedAt != nil {
		observed = timestamppb.New(*req.ObservedAt)
	}
	resp, err := c.stateClient.UpsertObservation(ctx, &statev1.UpsertObservationRequest{Domain: req.Domain, Metric: req.Metric, Period: req.Period, CategoryId: req.CategoryID, ProductId: req.ProductID, Dimension: req.Dimension, AmountMinor: req.AmountMinor, ValueMilli: req.ValueMilli, Unit: req.Unit, RateBasisPoints: req.RateBasisPoints, TextValue: req.TextValue, Source: req.Source, Quality: qualityToProto(req.Quality), ObservedAt: observed})
	if err != nil {
		return param.Observation{}, err
	}
	return observationFromProto(resp.GetObservation()), nil
}
func (c *Client) ListObservations(ctx context.Context, domain, period string) ([]param.Observation, error) {
	resp, err := c.stateClient.ListObservations(ctx, &statev1.ListObservationsRequest{Domain: domain, Period: period})
	if err != nil {
		return nil, err
	}
	result := make([]param.Observation, 0, len(resp.GetObservations()))
	for _, value := range resp.GetObservations() {
		result = append(result, observationFromProto(value))
	}
	return result, nil
}
func (c *Client) UpsertCategoryEconomics(ctx context.Context, req param.CategoryEconomicsRequest) (param.CategoryEconomics, error) {
	resp, err := c.stateClient.UpsertCategoryEconomics(ctx, &statev1.UpsertCategoryEconomicsRequest{CategoryId: req.CategoryID, Period: req.Period, AverageSellingPriceMinor: req.AverageSellingPriceMinor, AverageDirectCostMinor: req.AverageDirectCostMinor, VolumeMilli: req.VolumeMilli, VolumeUnit: req.VolumeUnit, RevenueMinor: req.RevenueMinor, Coverage: req.Coverage, Source: req.Source, Quality: qualityToProto(req.Quality)})
	if err != nil {
		return param.CategoryEconomics{}, err
	}
	return economicsFromProto(resp.GetEconomics()), nil
}
func (c *Client) ListCategoryEconomics(ctx context.Context, period string) ([]param.CategoryEconomics, error) {
	resp, err := c.stateClient.ListCategoryEconomics(ctx, &statev1.ListCategoryEconomicsRequest{Period: period})
	if err != nil {
		return nil, err
	}
	result := make([]param.CategoryEconomics, 0, len(resp.GetEconomics()))
	for _, value := range resp.GetEconomics() {
		result = append(result, economicsFromProto(value))
	}
	return result, nil
}
func (c *Client) GetBusinessSnapshot(ctx context.Context) (param.BusinessSnapshot, error) {
	resp, err := c.stateClient.GetBusinessSnapshot(ctx, &emptypb.Empty{})
	if err != nil {
		return param.BusinessSnapshot{}, err
	}
	return snapshotFromProto(resp.GetSnapshot()), nil
}

func questionnaireFromProto(value *statev1.Questionnaire) param.Questionnaire {
	if value == nil {
		return param.Questionnaire{}
	}
	questions := make([]param.Question, 0, len(value.GetQuestions()))
	for _, item := range value.GetQuestions() {
		options := make([]param.QuestionOption, 0, len(item.GetOptions()))
		for _, opt := range item.GetOptions() {
			options = append(options, param.QuestionOption{Value: opt.GetValue(), LabelKey: opt.GetLabelKey()})
		}
		question := param.Question{ID: item.GetId(), Type: questionTypeFromProto(item.GetType()), LabelKey: item.GetLabelKey(), HintKey: item.GetHintKey(), Section: item.GetSection(), Importance: importanceFromProto(item.GetImportance()), Options: options, AllowUnknown: item.GetAllowUnknown(), AllowApproximate: item.GetAllowApproximate(), MaxSelections: item.GetMaxSelections(), AllowOtherText: item.GetAllowOtherText()}
		if answer := item.GetAnswer(); answer != nil {
			var decoded any
			_ = json.Unmarshal([]byte(answer.GetValueJson()), &decoded)
			question.Answer = &param.QuestionnaireAnswer{Value: decoded, Quality: qualityFromProto(answer.GetQuality()), Source: answer.GetSource(), ObservedAt: protoTime(answer.GetObservedAt())}
		}
		questions = append(questions, question)
	}
	return param.Questionnaire{ID: value.GetId(), Mode: modeFromProto(value.GetMode()), Period: value.GetPeriod(), Status: questionnaireStatusFromProto(value.GetStatus()), CurrentQuestionID: value.GetCurrentQuestionId(), Questions: questions, CompletedCount: value.GetCompletedCount(), TotalCount: value.GetTotalCount()}
}
func observationFromProto(value *statev1.Observation) param.Observation {
	if value == nil {
		return param.Observation{}
	}
	return param.Observation{ID: value.GetId(), Domain: value.GetDomain(), Metric: value.GetMetric(), Period: value.GetPeriod(), CategoryID: value.CategoryId, ProductID: value.ProductId, Dimension: value.GetDimension(), AmountMinor: value.AmountMinor, ValueMilli: value.ValueMilli, Unit: value.GetUnit(), RateBasisPoints: value.RateBasisPoints, TextValue: value.TextValue, Source: value.GetSource(), Quality: qualityFromProto(value.GetQuality()), ObservedAt: protoTime(value.GetObservedAt()), CreatedAt: protoTime(value.GetCreatedAt()), UpdatedAt: protoTime(value.GetUpdatedAt())}
}
func economicsFromProto(value *statev1.CategoryEconomics) param.CategoryEconomics {
	if value == nil {
		return param.CategoryEconomics{}
	}
	return param.CategoryEconomics{ID: value.GetId(), CategoryID: value.GetCategoryId(), Period: value.GetPeriod(), AverageSellingPriceMinor: value.AverageSellingPriceMinor, AverageDirectCostMinor: value.AverageDirectCostMinor, VolumeMilli: value.VolumeMilli, VolumeUnit: value.GetVolumeUnit(), RevenueMinor: value.RevenueMinor, Coverage: value.GetCoverage(), Source: value.GetSource(), Quality: qualityFromProto(value.GetQuality())}
}
func snapshotFromProto(value *statev1.BusinessSnapshot) param.BusinessSnapshot {
	if value == nil {
		return param.BusinessSnapshot{}
	}
	p := value.GetProfile()
	result := param.BusinessSnapshot{GeneratedAt: protoTime(value.GetGeneratedAt()), AggregationSemantics: value.GetAggregationSemantics(), Capabilities: append([]string(nil), value.GetCapabilities()...)}
	if p != nil {
		result.Profile = param.SnapshotProfile{ID: p.GetId(), Name: p.GetName(), BusinessType: p.GetBusinessType(), BusinessSubtype: p.BusinessSubtype, BusinessModel: p.GetBusinessModel(), Granularity: p.GetGranularity(), Country: p.Country, Currency: p.GetCurrency(), Timezone: p.GetTimezone(), Stage: p.Stage, ApproximateSize: p.ApproximateSize, SetupCompleted: p.GetSetupCompleted()}
	}
	if behavior := value.GetBehaviorProfile(); behavior != nil {
		result.BehaviorProfile = param.BehaviorProfile{CostDrivers: append([]string(nil), behavior.GetCostDrivers()...), CostDriversOther: behavior.CostDriversOther,
			CostImpactLag: behavior.GetCostImpactLag(), RepricingLag: behavior.GetRepricingLag(), CapacityFlexibility: behavior.GetCapacityFlexibility(),
			CriticalResourceDependency: behavior.GetCriticalResourceDependency()}
	}
	for _, item := range value.GetOfferingGroups() {
		result.OfferingGroups = append(result.OfferingGroups, param.OfferingGroupSnapshot{ID: item.GetId(), Name: item.GetName()})
	}
	for _, item := range value.GetOfferings() {
		result.Offerings = append(result.Offerings, param.OfferingSnapshot{ID: item.GetId(), CategoryID: item.GetCategoryId(), Name: item.GetName(), Description: item.Description, UnitPrice: item.GetUnitPrice(), UnitCost: item.GetUnitCost(), Status: item.GetStatus()})
	}
	for _, item := range value.GetCategoryEconomics() {
		result.CategoryEconomics = append(result.CategoryEconomics, economicsFromProto(item))
	}
	for _, item := range value.GetObservations() {
		result.Observations = append(result.Observations, observationFromProto(item))
	}
	if q := value.GetQuality(); q != nil {
		result.Quality = param.QualitySummary{ProfileCompleteness: q.GetProfileCompleteness(), FinancialBaseline: q.GetFinancialBaseline(), CostStructure: q.GetCostStructure(), DemandData: q.GetDemandData(), EconomicContext: q.GetEconomicContext(), OverallCompleteness: q.GetOverallCompleteness(), DataConfidence: q.GetDataConfidence(), SimulationReadiness: q.GetSimulationReadiness(), Recommendations: append([]string(nil), q.GetRecommendations()...)}
	}
	if m := value.GetMonthly(); m != nil {
		result.Monthly = param.MonthlySummary{Period: m.GetPeriod(), Status: m.GetStatus(), Missing: append([]string(nil), m.GetMissing()...), NextRecommendation: m.GetNextRecommendation()}
	}
	for _, item := range value.GetMonthlyHistory() {
		result.MonthlyHistory = append(result.MonthlyHistory, param.MonthlySummary{Period: item.GetPeriod(), Status: item.GetStatus(), Missing: append([]string(nil), item.GetMissing()...), NextRecommendation: item.GetNextRecommendation()})
	}
	return result
}
func protoTime(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.AsTime()
}
func modeToProto(value string) statev1.QuestionnaireMode {
	return statev1.QuestionnaireMode(statev1.QuestionnaireMode_value["QUESTIONNAIRE_MODE_"+value])
}
func modeFromProto(value statev1.QuestionnaireMode) string {
	return stringName(value.String(), "QUESTIONNAIRE_MODE_")
}
func questionnaireStatusFromProto(value statev1.QuestionnaireStatus) string {
	return stringName(value.String(), "QUESTIONNAIRE_STATUS_")
}
func questionTypeFromProto(value statev1.QuestionType) string {
	return stringName(value.String(), "QUESTION_TYPE_")
}
func importanceFromProto(value statev1.QuestionImportance) string {
	return stringName(value.String(), "QUESTION_IMPORTANCE_")
}
func qualityToProto(value string) statev1.DataQuality {
	return statev1.DataQuality(statev1.DataQuality_value["DATA_QUALITY_"+value])
}
func qualityFromProto(value statev1.DataQuality) string {
	return stringName(value.String(), "DATA_QUALITY_")
}
func stringName(value, prefix string) string {
	if len(value) >= len(prefix) && value[:len(prefix)] == prefix {
		return value[len(prefix):]
	}
	return ""
}
