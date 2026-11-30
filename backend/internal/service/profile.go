// Package service berisi business logic dan hanya bergantung pada interface repository.
package service

import (
	"context"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

type ProfileService struct{ repo repository.ProfileRepository }

func NewProfileService(repo repository.ProfileRepository) *ProfileService {
	return &ProfileService{repo: repo}
}

// EnsureProfile membuat atau menyegarkan profil. userID dan email harus berasal dari token.
func (s *ProfileService) EnsureProfile(ctx context.Context, userID, email string) (*model.Profile, error) {
	p := &model.Profile{ID: userID, Email: email}
	if err := s.repo.Upsert(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}
