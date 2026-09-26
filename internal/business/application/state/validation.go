package state

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

var periodPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

func invalid(message string) error {
	return richerror.New("application.state.Validate").WithKind(richerror.KindInvalid).WithMessage(message)
}

func normalizePeriod(mode entity.QuestionnaireMode, period string, now time.Time, location *time.Location) (string, error) {
	period = strings.TrimSpace(period)
	if mode == entity.QuestionnaireOnboarding || mode == entity.QuestionnaireDataCompletion {
		return "INITIAL", nil
	}
	if period == "" {
		period = now.In(location).Format("2006-01")
	}
	if !periodPattern.MatchString(period) {
		return "", invalid("period must use YYYY-MM")
	}
	if period > now.In(location).Format("2006-01") {
		return "", invalid("future observation periods are not allowed")
	}
	return period, nil
}

func validateObservedPeriod(period string, now time.Time, location *time.Location) error {
	if !periodPattern.MatchString(period) {
		return invalid("period must use YYYY-MM")
	}
	if period > now.In(location).Format("2006-01") {
		return invalid("future observation periods are not allowed")
	}
	return nil
}

func businessLocation(business *entity.Business) *time.Location {
	location, err := time.LoadLocation(business.Timezone)
	if err != nil {
		return time.UTC
	}
	return location
}

func validMode(mode entity.QuestionnaireMode) bool {
	return mode == entity.QuestionnaireOnboarding || mode == entity.QuestionnaireMonthlyCheckin || mode == entity.QuestionnaireDataCompletion
}

func validQuality(quality entity.DataQuality) bool {
	return quality == entity.QualityExact || quality == entity.QualityApproximate || quality == entity.QualityUnknown || quality == entity.QualitySkipped
}

func validSource(source entity.DataSource) bool {
	return source == entity.SourceUserReported || source == entity.SourceBusinessObserved || source == entity.SourceImported || source == entity.SourceExternal || source == entity.SourceDerived
}

func validateJSON(value json.RawMessage) bool {
	return len(value) > 0 && json.Valid(value)
}
