package state

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/lib/pq"

	"simora/internal/business/adapter/psql"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

type Repository struct{ conn *psql.PsqlDB }

func New(conn *psql.PsqlDB) *Repository { return &Repository{conn: conn} }

func dbError(op, message string, err error) error {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return richerror.New(richerror.Op(op)).WithErr(err).WithKind(richerror.KindNotFound).WithMessage("related business data was not found")
		case "23505":
			return richerror.New(richerror.Op(op)).WithErr(err).WithKind(richerror.KindConflict).WithMessage("business data already exists")
		case "23514", "23502", "22003", "22P02":
			return richerror.New(richerror.Op(op)).WithErr(err).WithKind(richerror.KindInvalid).WithMessage("business data is invalid")
		}
	}
	return richerror.New(richerror.Op(op)).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(message)
}

func (r *Repository) GetOrCreateSession(ctx context.Context, businessID uint64, mode entity.QuestionnaireMode, period string) (*entity.QuestionnaireSession, error) {
	const op = "repository.psql.state.GetOrCreateSession"
	const query = `
		INSERT INTO questionnaire_sessions (business_id, mode, period_key)
		VALUES ($1, $2, $3)
		ON CONFLICT (business_id, mode, period_key) DO UPDATE SET updated_at = questionnaire_sessions.updated_at
		RETURNING id, business_id, mode, period_key, status, current_question_id,
		          started_at, updated_at, completed_at`
	var session entity.QuestionnaireSession
	if err := r.conn.Conn().QueryRowContext(ctx, query, businessID, mode, period).Scan(
		&session.ID, &session.BusinessID, &session.Mode, &session.Period, &session.Status,
		&session.CurrentQuestionID, &session.StartedAt, &session.UpdatedAt, &session.CompletedAt,
	); err != nil {
		return nil, dbError(op, "get questionnaire failed", err)
	}
	return &session, nil
}

func (r *Repository) GetAnswers(ctx context.Context, sessionID uint64) (map[string]entity.QuestionnaireAnswer, error) {
	const op = "repository.psql.state.GetAnswers"
	rows, err := r.conn.Conn().QueryContext(ctx, `
		SELECT session_id, question_id, value_json, quality, source, observed_at
		FROM questionnaire_answers WHERE session_id = $1`, sessionID)
	if err != nil {
		return nil, dbError(op, "get questionnaire answers failed", err)
	}
	defer rows.Close()
	result := make(map[string]entity.QuestionnaireAnswer)
	for rows.Next() {
		var answer entity.QuestionnaireAnswer
		if err := rows.Scan(&answer.SessionID, &answer.QuestionID, &answer.Value, &answer.Quality, &answer.Source, &answer.ObservedAt); err != nil {
			return nil, dbError(op, "get questionnaire answers failed", err)
		}
		result[answer.QuestionID] = answer
	}
	if err := rows.Err(); err != nil {
		return nil, dbError(op, "get questionnaire answers failed", err)
	}
	return result, nil
}

func (r *Repository) UpsertAnswer(ctx context.Context, sessionID uint64, answer entity.QuestionnaireAnswer, currentQuestionID string) error {
	const op = "repository.psql.state.UpsertAnswer"
	tx, err := r.conn.Conn().BeginTx(ctx, nil)
	if err != nil {
		return dbError(op, "save questionnaire answer failed", err)
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO questionnaire_answers (session_id, question_id, value_json, quality, source, observed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (session_id, question_id) DO UPDATE SET
		 value_json = EXCLUDED.value_json, quality = EXCLUDED.quality,
		 source = EXCLUDED.source, observed_at = EXCLUDED.observed_at`,
		sessionID, answer.QuestionID, answer.Value, answer.Quality, answer.Source, answer.ObservedAt)
	if err != nil {
		return dbError(op, "save questionnaire answer failed", err)
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE questionnaire_sessions SET current_question_id = $1,
		 status = CASE WHEN status = 'COMPLETE' THEN status ELSE 'IN_PROGRESS' END,
		 updated_at = NOW(), completed_at = CASE WHEN status = 'COMPLETE' THEN completed_at ELSE NULL END
		 WHERE id = $2`, currentQuestionID, sessionID)
	if err != nil {
		return dbError(op, "save questionnaire answer failed", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return richerror.New(op).WithKind(richerror.KindNotFound).WithMessage("questionnaire not found")
	}
	if err := tx.Commit(); err != nil {
		return dbError(op, "save questionnaire answer failed", err)
	}
	return nil
}

func (r *Repository) CompleteSession(ctx context.Context, sessionID uint64) error {
	const op = "repository.psql.state.CompleteSession"
	result, err := r.conn.Conn().ExecContext(ctx, `
		UPDATE questionnaire_sessions SET status = 'COMPLETE', completed_at = NOW(), updated_at = NOW()
		WHERE id = $1`, sessionID)
	if err != nil {
		return dbError(op, "complete questionnaire failed", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return richerror.New(op).WithKind(richerror.KindNotFound).WithMessage("questionnaire not found")
	}
	return nil
}

func (r *Repository) UpsertObservation(ctx context.Context, observation *entity.BusinessObservation) error {
	const op = "repository.psql.state.UpsertObservation"
	const query = `
		INSERT INTO business_observations (
		 business_id, domain, metric, period_month, category_id, product_id, dimension,
		 amount_minor, value_milli, unit, rate_basis_points, text_value, source, quality, observed_at
		) VALUES ($1, $2, $3, TO_DATE($4 || '-01', 'YYYY-MM-DD'), $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (business_id, domain, metric, period_month,
		 COALESCE(category_id, 0), COALESCE(product_id, 0), dimension)
		DO UPDATE SET amount_minor = EXCLUDED.amount_minor, value_milli = EXCLUDED.value_milli,
		 unit = EXCLUDED.unit, rate_basis_points = EXCLUDED.rate_basis_points,
		 text_value = EXCLUDED.text_value, source = EXCLUDED.source, quality = EXCLUDED.quality,
		 observed_at = EXCLUDED.observed_at, updated_at = NOW()
		RETURNING id, created_at, updated_at`
	if err := r.conn.Conn().QueryRowContext(ctx, query,
		observation.BusinessID, observation.Domain, observation.Metric, observation.Period,
		observation.CategoryID, observation.ProductID, observation.Dimension,
		observation.AmountMinor, observation.ValueMilli, observation.Unit,
		observation.RateBasisPoints, observation.TextValue, observation.Source,
		observation.Quality, observation.ObservedAt,
	).Scan(&observation.ID, &observation.CreatedAt, &observation.UpdatedAt); err != nil {
		return dbError(op, "save business observation failed", err)
	}
	return nil
}

func scanObservation(scanner interface{ Scan(...any) error }) (*entity.BusinessObservation, error) {
	var value entity.BusinessObservation
	err := scanner.Scan(&value.ID, &value.BusinessID, &value.Domain, &value.Metric, &value.Period,
		&value.CategoryID, &value.ProductID, &value.Dimension, &value.AmountMinor,
		&value.ValueMilli, &value.Unit, &value.RateBasisPoints, &value.TextValue,
		&value.Source, &value.Quality, &value.ObservedAt, &value.CreatedAt, &value.UpdatedAt)
	return &value, err
}

func (r *Repository) ListObservations(ctx context.Context, businessID uint64, domain entity.ObservationDomain, period string) ([]entity.BusinessObservation, error) {
	const op = "repository.psql.state.ListObservations"
	query := `SELECT id, business_id, domain, metric, TO_CHAR(period_month, 'YYYY-MM'),
	 category_id, product_id, dimension, amount_minor, value_milli, unit, rate_basis_points,
	 text_value, source, quality, observed_at, created_at, updated_at
	 FROM business_observations WHERE business_id = $1`
	args := []any{businessID}
	if domain != "" {
		args = append(args, domain)
		query += ` AND domain = $2`
	}
	if period != "" {
		args = append(args, period)
		query += ` AND period_month = TO_DATE($` + strconv.Itoa(len(args)) + ` || '-01', 'YYYY-MM-DD')`
	}
	query += ` ORDER BY period_month DESC, domain, metric, id`
	rows, err := r.conn.Conn().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, dbError(op, "list business observations failed", err)
	}
	defer rows.Close()
	result := make([]entity.BusinessObservation, 0)
	for rows.Next() {
		value, err := scanObservation(rows)
		if err != nil {
			return nil, dbError(op, "list business observations failed", err)
		}
		result = append(result, *value)
	}
	if err := rows.Err(); err != nil {
		return nil, dbError(op, "list business observations failed", err)
	}
	return result, nil
}

func (r *Repository) UpsertCategoryEconomics(ctx context.Context, value *entity.CategoryEconomics) error {
	const op = "repository.psql.state.UpsertCategoryEconomics"
	const query = `
		INSERT INTO category_economics (
		 business_id, category_id, period_month, average_selling_price_minor,
		 average_direct_cost_minor, volume_milli, volume_unit, revenue_minor,
		 coverage, source, quality
		) VALUES ($1, $2, TO_DATE($3 || '-01', 'YYYY-MM-DD'), $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (business_id, category_id, period_month) DO UPDATE SET
		 average_selling_price_minor = EXCLUDED.average_selling_price_minor,
		 average_direct_cost_minor = EXCLUDED.average_direct_cost_minor,
		 volume_milli = EXCLUDED.volume_milli, volume_unit = EXCLUDED.volume_unit,
		 revenue_minor = EXCLUDED.revenue_minor, coverage = EXCLUDED.coverage,
		 source = EXCLUDED.source, quality = EXCLUDED.quality, updated_at = NOW()
		RETURNING id, created_at, updated_at`
	if err := r.conn.Conn().QueryRowContext(ctx, query, value.BusinessID, value.CategoryID, value.Period,
		value.AverageSellingPriceMinor, value.AverageDirectCostMinor, value.VolumeMilli,
		value.VolumeUnit, value.RevenueMinor, value.Coverage, value.Source, value.Quality,
	).Scan(&value.ID, &value.CreatedAt, &value.UpdatedAt); err != nil {
		return dbError(op, "save category economics failed", err)
	}
	return nil
}

func (r *Repository) ListCategoryEconomics(ctx context.Context, businessID uint64, period string) ([]entity.CategoryEconomics, error) {
	const op = "repository.psql.state.ListCategoryEconomics"
	query := `SELECT id, business_id, category_id, TO_CHAR(period_month, 'YYYY-MM'),
	 average_selling_price_minor, average_direct_cost_minor, volume_milli, volume_unit,
	 revenue_minor, coverage, source, quality, created_at, updated_at
	 FROM category_economics WHERE business_id = $1`
	args := []any{businessID}
	if period != "" {
		query += ` AND period_month = TO_DATE($2 || '-01', 'YYYY-MM-DD')`
		args = append(args, period)
	}
	query += ` ORDER BY period_month DESC, category_id`
	rows, err := r.conn.Conn().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, dbError(op, "list category economics failed", err)
	}
	defer rows.Close()
	result := make([]entity.CategoryEconomics, 0)
	for rows.Next() {
		var value entity.CategoryEconomics
		if err := rows.Scan(&value.ID, &value.BusinessID, &value.CategoryID, &value.Period,
			&value.AverageSellingPriceMinor, &value.AverageDirectCostMinor, &value.VolumeMilli,
			&value.VolumeUnit, &value.RevenueMinor, &value.Coverage, &value.Source,
			&value.Quality, &value.CreatedAt, &value.UpdatedAt); err != nil {
			return nil, dbError(op, "list category economics failed", err)
		}
		result = append(result, value)
	}
	if err := rows.Err(); err != nil {
		return nil, dbError(op, "list category economics failed", err)
	}
	return result, nil
}

func (r *Repository) GetSession(ctx context.Context, businessID uint64, mode entity.QuestionnaireMode, period string) (*entity.QuestionnaireSession, error) {
	const op = "repository.psql.state.GetSession"
	var session entity.QuestionnaireSession
	err := r.conn.Conn().QueryRowContext(ctx, `SELECT id, business_id, mode, period_key, status,
	 current_question_id, started_at, updated_at, completed_at FROM questionnaire_sessions
	 WHERE business_id = $1 AND mode = $2 AND period_key = $3`, businessID, mode, period).Scan(
		&session.ID, &session.BusinessID, &session.Mode, &session.Period, &session.Status,
		&session.CurrentQuestionID, &session.StartedAt, &session.UpdatedAt, &session.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, richerror.New(op).WithKind(richerror.KindNotFound).WithMessage("questionnaire not found")
	}
	if err != nil {
		return nil, dbError(op, "get questionnaire failed", err)
	}
	return &session, nil
}

func (r *Repository) ListSessions(ctx context.Context, businessID uint64, mode entity.QuestionnaireMode) ([]entity.QuestionnaireSession, error) {
	const op = "repository.psql.state.ListSessions"
	rows, err := r.conn.Conn().QueryContext(ctx, `SELECT id, business_id, mode, period_key, status,
	 current_question_id, started_at, updated_at, completed_at FROM questionnaire_sessions
	 WHERE business_id = $1 AND mode = $2 ORDER BY period_key DESC`, businessID, mode)
	if err != nil {
		return nil, dbError(op, "list questionnaires failed", err)
	}
	defer rows.Close()
	result := make([]entity.QuestionnaireSession, 0)
	for rows.Next() {
		var session entity.QuestionnaireSession
		if err := rows.Scan(&session.ID, &session.BusinessID, &session.Mode, &session.Period, &session.Status,
			&session.CurrentQuestionID, &session.StartedAt, &session.UpdatedAt, &session.CompletedAt); err != nil {
			return nil, dbError(op, "list questionnaires failed", err)
		}
		result = append(result, session)
	}
	if err := rows.Err(); err != nil {
		return nil, dbError(op, "list questionnaires failed", err)
	}
	return result, nil
}

func CurrentPeriod(now time.Time, location *time.Location) string {
	return now.In(location).Format("2006-01")
}
