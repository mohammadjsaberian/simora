package business

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"simora/internal/panel/param"
)

func normalizedMode(c echo.Context) (string, error) {
	mode := strings.ToUpper(strings.TrimSpace(c.Param("mode")))
	switch mode {
	case "ONBOARDING", "MONTHLY_CHECKIN", "DATA_COMPLETION":
		return mode, nil
	}
	return "", echo.NewHTTPError(http.StatusBadRequest, "invalid questionnaire mode")
}

func (h *Handler) GetQuestionnaire(c echo.Context) (any, error) {
	mode, err := normalizedMode(c)
	if err != nil {
		return nil, err
	}
	return h.businessClient.GetQuestionnaire(c.Request().Context(), mode, c.QueryParam("period"))
}
func (h *Handler) PutAnswer(c echo.Context) (any, error) {
	mode, err := normalizedMode(c)
	if err != nil {
		return nil, err
	}
	var req param.PutAnswerRequest
	if err := c.Bind(&req); err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid answer")
	}
	return h.businessClient.PutAnswer(c.Request().Context(), mode, c.QueryParam("period"), c.Param("questionID"), req)
}
func (h *Handler) CompleteQuestionnaire(c echo.Context) (any, error) {
	mode, err := normalizedMode(c)
	if err != nil {
		return nil, err
	}
	return h.businessClient.CompleteQuestionnaire(c.Request().Context(), mode, c.QueryParam("period"))
}
func (h *Handler) GetSnapshot(c echo.Context) (any, error) {
	snapshot, err := h.businessClient.GetBusinessSnapshot(c.Request().Context())
	if err != nil {
		return nil, err
	}
	normalizeSnapshotCollections(&snapshot)
	return snapshot, nil
}

func normalizeSnapshotCollections(snapshot *param.BusinessSnapshot) {
	if snapshot.Capabilities == nil {
		snapshot.Capabilities = []string{}
	}
	if snapshot.BehaviorProfile.CostDrivers == nil {
		snapshot.BehaviorProfile.CostDrivers = []string{}
	}
	if snapshot.OfferingGroups == nil {
		snapshot.OfferingGroups = []param.OfferingGroupSnapshot{}
	}
	if snapshot.Offerings == nil {
		snapshot.Offerings = []param.OfferingSnapshot{}
	}
	if snapshot.CategoryEconomics == nil {
		snapshot.CategoryEconomics = []param.CategoryEconomics{}
	}
	if snapshot.Observations == nil {
		snapshot.Observations = []param.Observation{}
	}
	if snapshot.Quality.Recommendations == nil {
		snapshot.Quality.Recommendations = []string{}
	}
	if snapshot.Monthly.Missing == nil {
		snapshot.Monthly.Missing = []string{}
	}
	if snapshot.MonthlyHistory == nil {
		snapshot.MonthlyHistory = []param.MonthlySummary{}
	}
	for index := range snapshot.MonthlyHistory {
		if snapshot.MonthlyHistory[index].Missing == nil {
			snapshot.MonthlyHistory[index].Missing = []string{}
		}
	}
}
func (h *Handler) UpsertObservation(c echo.Context) (any, error) {
	var req param.ObservationRequest
	if err := c.Bind(&req); err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid observation")
	}
	return h.businessClient.UpsertObservation(c.Request().Context(), req)
}
func (h *Handler) ListObservations(c echo.Context) (any, error) {
	return h.businessClient.ListObservations(c.Request().Context(), strings.ToUpper(c.QueryParam("domain")), c.QueryParam("period"))
}
func (h *Handler) UpsertCategoryEconomics(c echo.Context) (any, error) {
	var req param.CategoryEconomicsRequest
	if err := c.Bind(&req); err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid category economics")
	}
	return h.businessClient.UpsertCategoryEconomics(c.Request().Context(), req)
}
func (h *Handler) ListCategoryEconomics(c echo.Context) (any, error) {
	return h.businessClient.ListCategoryEconomics(c.Request().Context(), c.QueryParam("period"))
}
