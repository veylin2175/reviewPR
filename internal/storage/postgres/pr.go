package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/lib/pq"
	"math/rand"
	"reviewPR/internal/domain/models"
	"reviewPR/internal/storage"
	"strings"
)

// CreatePR создает PR и назначает ревьюверов в одной транзакции.
func (s *Storage) CreatePR(ctx context.Context, pr *models.PullRequest, reviewerInternalIDs []int64) error {
	const op = "storage.postgres.CreatePR"

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: failed to begin transaction: %w", op, err)
	}
	defer func() {
		if r := recover(); r != nil {
			err = tx.Rollback()
			if err != nil {
				return
			}
			panic(r)
		}
	}()

	prQuery := `
		INSERT INTO pull_requests (external_pr_id, title, author_id, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	var prID int64
	prRow := tx.QueryRowContext(ctx, prQuery, pr.ExternalID, pr.Title, pr.AuthorID, pr.Status)
	if err = prRow.Scan(&prID); err != nil {
		scanErr := err
		if rErr := tx.Rollback(); rErr != nil {
			return fmt.Errorf("%s: failed to rollback: %w, %w", op, rErr, scanErr)
		}
		var pqErr *pq.Error
		if errors.As(scanErr, &pqErr) && pqErr.Code == "23505" {
			return storage.ErrPRExists
		}
		if errors.Is(scanErr, sql.ErrNoRows) {
			return fmt.Errorf("%s: insert failed: %w", op, scanErr)
		}
		return fmt.Errorf("%s: failed to insert PR: %w", op, scanErr)
	}
	pr.ID = prID

	if len(reviewerInternalIDs) > 0 {
		var valueStrings []string
		var valueArgs []interface{}

		argNum := 1
		for _, reviewerID := range reviewerInternalIDs {
			valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d)", argNum, argNum+1))
			valueArgs = append(valueArgs, prID)
			valueArgs = append(valueArgs, reviewerID)
			argNum += 2
		}

		reviewerQuery := fmt.Sprintf(`
			INSERT INTO pr_reviewers (pr_id, reviewer_id)
			VALUES %s
		`, strings.Join(valueStrings, ", "))

		_, err = tx.ExecContext(ctx, reviewerQuery, valueArgs...)
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				return err
			}
			return fmt.Errorf("%s: failed to insert reviewers: %w", op, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("%s: failed to commit transaction: %w", op, err)
	}

	return nil
}

// MarkPRMerged помечает PR как MERGED.
func (s *Storage) MarkPRMerged(ctx context.Context, prExternalID string) (*models.PullRequest, error) {
	const op = "storage.postgres.MarkPRMerged"

	query := `
		UPDATE pull_requests 
		SET status = 'MERGED', merged_at = NOW(), updated_at = NOW()
		WHERE external_pr_id = $1 AND status != 'MERGED'
		RETURNING id, external_pr_id, title, author_id, status, created_at, updated_at, merged_at
	`

	pr := &models.PullRequest{}

	err := s.DB.QueryRowContext(ctx, query, prExternalID).Scan(
		&pr.ID,
		&pr.ExternalID,
		&pr.Title,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
		&pr.UpdatedAt,
		&pr.MergedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			existingPR, err := s.GetPRByExternalID(ctx, prExternalID)
			if err != nil {
				return nil, storage.ErrPRNotFound
			}
			if existingPR.Status == models.StatusMerged {
				return existingPR, storage.ErrPRMerged
			}
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pr, nil
}

// GetPRByExternalID находит PR по внешнему ID.
func (s *Storage) GetPRByExternalID(ctx context.Context, prExternalID string) (*models.PullRequest, error) {
	const op = "storage.postgres.GetPRByExternalID"
	query := `
		SELECT id, external_pr_id, title, author_id, status, created_at, updated_at
		FROM pull_requests
		WHERE external_pr_id = $1
	`
	pr := &models.PullRequest{}
	err := s.DB.QueryRowContext(ctx, query, prExternalID).Scan(
		&pr.ID,
		&pr.ExternalID,
		&pr.Title,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
		&pr.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, storage.ErrPRNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pr, nil
}

// GetReviewingPRs возвращает PR, где пользователь является ревьювером.
func (s *Storage) GetReviewingPRs(ctx context.Context, reviewerExternalID string) ([]models.PullRequest, error) {
	const op = "storage.postgres.GetReviewingPRs"

	query := `
		SELECT 
			pr.id, pr.external_pr_id, pr.title, pr.author_id, pr.status, 
			pr.created_at, pr.updated_at, pr.merged_at
		FROM pull_requests AS pr
		JOIN pr_reviewers AS prr ON pr.id = prr.pr_id
		JOIN users AS u ON prr.reviewer_id = u.id
		WHERE u.external_user_id = $1
	`

	rows, err := s.DB.QueryContext(ctx, query, reviewerExternalID)
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}
	defer rows.Close()

	var prs []models.PullRequest
	for rows.Next() {
		var pr models.PullRequest

		if err = rows.Scan(
			&pr.ID,
			&pr.ExternalID,
			&pr.Title,
			&pr.AuthorID,
			&pr.Status,
			&pr.CreatedAt,
			&pr.UpdatedAt,
			&pr.MergedAt,
		); err != nil {
			return nil, fmt.Errorf("%s: row scan failed: %w", op, err)
		}
		prs = append(prs, pr)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("%s: rows iteration error: %w", op, rows.Err())
	}

	return prs, nil
}

// ReplaceReviewer заменяет ревьювера в PR.
func (s *Storage) ReplaceReviewer(ctx context.Context, prExternalID string, oldReviewerInternalID int64, newReviewerInternalID int64) error {
	const op = "storage.postgres.ReplaceReviewer"

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: failed to begin transaction: %w", op, err)
	}

	rollback := func(tx *sql.Tx, originalErr error) error {
		if rErr := tx.Rollback(); rErr != nil {
			return fmt.Errorf("%s: failed to rollback: %w (original error: %v)", op, rErr, originalErr)
		}
		return originalErr
	}

	var prInternalID int64
	prQuery := `SELECT id FROM pull_requests WHERE external_pr_id = $1`
	err = tx.QueryRowContext(ctx, prQuery, prExternalID).Scan(&prInternalID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return rollback(tx, storage.ErrPRNotFound)
		}
		return rollback(tx, fmt.Errorf("%s: failed to get PR internal ID: %w", op, err))
	}

	deleteQuery := `
		DELETE FROM pr_reviewers
		WHERE pr_id = $1 AND reviewer_id = $2
	`
	res, err := tx.ExecContext(ctx, deleteQuery, prInternalID, oldReviewerInternalID)
	if err != nil {
		return rollback(tx, fmt.Errorf("%s: failed to delete old reviewer: %w", op, err))
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return rollback(tx, storage.ErrNotAssigned)
	}

	insertQuery := `
		INSERT INTO pr_reviewers (pr_id, reviewer_id)
		VALUES ($1, $2)
	`
	_, err = tx.ExecContext(ctx, insertQuery, prInternalID, newReviewerInternalID)
	if err != nil {
		return rollback(tx, fmt.Errorf("%s: failed to insert new reviewer: %w", op, err))
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("%s: failed to commit transaction: %w", op, err)
	}

	return nil
}

// ReplaceReviewersInOpenPRs выполняет замену всех деактивируемых ревьюеров
// на новых активных кандидатов в открытых PR в рамках единой транзакции.
func (s *Storage) ReplaceReviewersInOpenPRs(ctx context.Context, teamID int64, deactivatedUserIDs []int) error {
	const op = "storage.ReplaceReviewersInOpenPRs"

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: begin tx failed: %w", op, err)
	}
	defer tx.Rollback()

	activeCandidatesQuery := `
        SELECT id FROM users
        WHERE team_id = $1 AND is_active = TRUE AND id != ANY($2)`

	rows, err := tx.QueryContext(ctx, activeCandidatesQuery, teamID, pq.Array(deactivatedUserIDs))
	if err != nil {
		return fmt.Errorf("%s: query active candidates failed: %w", op, err)
	}
	defer rows.Close()

	var activeCandidateIDs []int
	for rows.Next() {
		var id int
		if err = rows.Scan(&id); err != nil {
			return fmt.Errorf("%s: scan active candidate failed: %w", op, err)
		}
		activeCandidateIDs = append(activeCandidateIDs, id)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("%s: rows iteration error: %w", op, err)
	}

	if len(activeCandidateIDs) == 0 {
		return storage.ErrNoCandidate
	}

	openPRsToUpdateQuery := `
        SELECT pr_r.pr_id, pr_r.reviewer_id
        FROM pr_reviewers pr_r
        JOIN pull_requests pr ON pr_r.pr_id = pr.id
        WHERE pr.status = 'OPEN' AND pr_r.reviewer_id = ANY($1)`

	rows, err = tx.QueryContext(ctx, openPRsToUpdateQuery, pq.Array(deactivatedUserIDs))
	if err != nil {
		return fmt.Errorf("%s: query open PRs failed: %w", op, err)
	}
	defer rows.Close()
	type prAssignment struct {
		PRID          int
		OldReviewerID int
	}

	var assignmentsToReplace []prAssignment

	for rows.Next() {
		var a prAssignment
		if err = rows.Scan(&a.PRID, &a.OldReviewerID); err != nil {
			return fmt.Errorf("%s: scan assignment failed: %w", op, err)
		}
		assignmentsToReplace = append(assignmentsToReplace, a)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("%s: assignments iteration error: %w", op, err)
	}

	replaceQuery := `
        UPDATE pr_reviewers SET reviewer_id = $1
        WHERE pr_id = $2 AND reviewer_id = $3`

	for _, assignment := range assignmentsToReplace {

		newReviewerID := activeCandidateIDs[rand.Intn(len(activeCandidateIDs))]

		_, err = tx.ExecContext(ctx, replaceQuery, newReviewerID, assignment.PRID, assignment.OldReviewerID)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("%s: failed to replace reviewer for PR %d: %w", op, assignment.PRID, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("%s: commit failed: %w", op, err)
	}

	return nil
}
