package service

import (
	"context"
	"fmt"
	"math/rand"
	"reviewPR/internal/domain/models"
	"reviewPR/internal/storage"
	"time"
)

const requiredReviewers = 2

// HandleCreatePR обрабатывает запрос на создание PR, выбирает ревьюверов и сохраняет PR.
func (s *Service) HandleCreatePR(ctx context.Context, authorExternalID string, prTitle string, prExternalID string, teamName string) (*models.PullRequest, error) {
	const op = "service.HandleCreatePR"

	team, err := s.repo.GetTeamByName(ctx, teamName)
	if err != nil {
		s.log.Error(op, "GetTeamByName", err)
		return nil, err
	}

	author, err := s.repo.GetUserByExternalID(ctx, authorExternalID)
	if err != nil {
		s.log.Error(op, "GetUserByExternalID", err)
		return nil, err
	}

	if author.TeamID != team.ID {
		return nil, fmt.Errorf("%s: author %s is not a member of team %s", op, authorExternalID, teamName)
	}

	excludeIDs := []int64{author.ID}
	candidates, err := s.repo.GetActiveTeamMembers(ctx, team.ID, excludeIDs)
	if err != nil {
		s.log.Error(op, "GetActiveTeamMembers", err)
		return nil, fmt.Errorf("%s: get active team members failed: %w", op, err)
	}

	reviewers, err := selectRandomReviewers(candidates, requiredReviewers)
	if err != nil {
		s.log.Error(op, "selectRandomReviewers", err)
		return nil, storage.ErrNoCandidate
	}

	reviewerInternalIDs := make([]int64, len(reviewers))
	reviewerExternalIDs := make([]string, len(reviewers))
	for i, r := range reviewers {
		reviewerInternalIDs[i] = r.ID
		reviewerExternalIDs[i] = r.ExternalID
	}

	pr := &models.PullRequest{
		ExternalID:        prExternalID,
		Title:             prTitle,
		AuthorID:          author.ID,
		Status:            models.StatusOpen,
		AssignedReviewers: reviewerExternalIDs,
	}

	if err = s.repo.CreatePR(ctx, pr, reviewerInternalIDs); err != nil {
		return nil, err
	}

	return pr, nil
}

// HandleMarkPRMerged помечает Pull Request как MERGED.
func (s *Service) HandleMarkPRMerged(ctx context.Context, prExternalID string) (*models.PullRequest, error) {
	pr, err := s.repo.MarkPRMerged(ctx, prExternalID)
	if err != nil {
		return nil, err
	}

	return pr, nil
}

// HandleReplaceReviewer выполняет замену одного ревьювера на другого.
func (s *Service) HandleReplaceReviewer(ctx context.Context, prExternalID string, oldReviewerExternalID string) (*models.PullRequest, error) {
	const op = "service.HandleReplaceReviewer"

	pr, err := s.repo.GetPRByExternalID(ctx, prExternalID)
	if err != nil {
		s.log.Error(op, "GetPRByExternalID", err)
		return nil, err
	}
	if pr.Status == models.StatusMerged {
		return nil, storage.ErrPRMerged
	}

	oldReviewer, err := s.repo.GetUserByExternalID(ctx, oldReviewerExternalID)
	if err != nil {
		s.log.Error(op, "GetUserByExternalID", err)
		return nil, storage.ErrUserNotFound
	}

	author, err := s.repo.GetUserByInternalID(ctx, pr.AuthorID)
	if err != nil {
		s.log.Error(op, "GetUserByInternalID", err)
		return nil, fmt.Errorf("%s: data integrity error: author not found by internal ID %d: %w", op, pr.AuthorID, err)
	}

	excludeIDs := []int64{author.ID, oldReviewer.ID}

	candidates, err := s.repo.GetActiveTeamMembers(ctx, author.TeamID, excludeIDs)
	if err != nil {
		s.log.Error(op, "GetActiveTeamMembers", err)
		return nil, fmt.Errorf("%s: get replacement candidates failed: %w", op, err)
	}

	const requiredReplacement = 1
	replacement, err := selectRandomReviewers(candidates, requiredReplacement)
	if err != nil {
		s.log.Error(op, "selectRandomReviewers", err)
		return nil, storage.ErrNoCandidate
	}
	newReviewer := replacement[0]

	err = s.repo.ReplaceReviewer(ctx, prExternalID, oldReviewer.ID, newReviewer.ID)
	if err != nil {
		s.log.Error(op, "ReplaceReviewer", err)
		return nil, fmt.Errorf("%s: replace reviewer failed: %w", op, err)
	}

	pr.AssignedReviewers = []string{newReviewer.ExternalID}
	return pr, nil
}

// HandleGetReviewingPRs возвращает PR, где пользователь является ревьювером.
func (s *Service) HandleGetReviewingPRs(ctx context.Context, reviewerExternalID string) ([]models.PullRequest, error) {
	prs, err := s.repo.GetReviewingPRs(ctx, reviewerExternalID)
	if err != nil {
		return nil, err
	}

	return prs, nil
}

// selectRandomReviewers выбирает N случайных ревьюеров из списка кандидатов.
func selectRandomReviewers(candidates []models.User, count int) ([]models.User, error) {
	if len(candidates) < count {
		return nil, storage.ErrNoCandidate
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	r.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	return candidates[:count], nil
}
