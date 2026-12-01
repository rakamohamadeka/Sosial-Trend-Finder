package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

type fakeSearches struct {
	repository.SearchRepository
	created *repository.NewSearch
}

func (f *fakeSearches) PlatformID(context.Context, string) (int16, error) { return 7, nil }

func (f *fakeSearches) Create(_ context.Context, s repository.NewSearch) (string, string, error) {
	f.created = &s
	return "job-1", "pending", nil
}

func TestSearchCreate(t *testing.T) {
	tests := []struct {
		name, term, want string // want kosong = ditolak
	}{
		{"dinormalkan", "  Kopi \t SUSU ", "kopi susu"},
		{"100 karakter non-ASCII", strings.Repeat("é", 100), strings.Repeat("é", 100)},
		{"kosong", "   ", ""},
		{"terlalu panjang", strings.Repeat("a", 101), ""},
		{"karakter kontrol", "kopi\x00", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeSearches{}
			_, _, err := NewSearchService(repo).Create(context.Background(), "user-a", tt.term, "youtube", "7d")
			if tt.want == "" {
				if !errors.Is(err, ErrInvalidTerm) || repo.created != nil {
					t.Fatalf("err = %v, created = %v", err, repo.created)
				}
				return
			}
			want := repository.NewSearch{UserID: "user-a", Term: tt.want, Region: "ID", Platform: "youtube", PlatformID: 7, TimeRange: "7d"}
			if err != nil || *repo.created != want {
				t.Fatalf("err = %v, created = %+v", err, repo.created)
			}
		})
	}
}
