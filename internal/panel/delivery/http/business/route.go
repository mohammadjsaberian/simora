package business

import (
	"github.com/labstack/echo/v4"

	"simora/internal/panel/delivery/http/responder"
)

func RegisterRoutes(group *echo.Group, handler *Handler) {
	business := group.Group("/business")
	business.GET("/profile", responder.Wrap(handler.GetProfile))
	business.PUT("/setup", responder.Wrap(handler.CompleteSetup))
	business.GET("/snapshot", responder.Wrap(handler.GetSnapshot))
	business.GET("/questionnaires/:mode", responder.Wrap(handler.GetQuestionnaire))
	business.PUT("/questionnaires/:mode/answers/:questionID", responder.Wrap(handler.PutAnswer))
	business.POST("/questionnaires/:mode/complete", responder.Wrap(handler.CompleteQuestionnaire))
	business.GET("/observations", responder.Wrap(handler.ListObservations))
	business.PUT("/observations", responder.Wrap(handler.UpsertObservation))
	business.GET("/category-economics", responder.Wrap(handler.ListCategoryEconomics))
	business.PUT("/category-economics", responder.Wrap(handler.UpsertCategoryEconomics))
}
