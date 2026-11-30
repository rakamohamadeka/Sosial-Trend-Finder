package provider

import (
	"errors"
	"testing"
)

// fake hanya memenuhi Name; method lain tidak dipanggil registry.
type fake struct {
	TrendProvider
	name string
}

func (f fake) Name() string { return f.name }

func TestNewRegistry(t *testing.T) {
	tests := []struct {
		name  string
		codes []string
		ok    bool
	}{
		{"kosong", nil, true},
		{"kode seed", []string{YouTube, Wikipedia, GoogleTrends}, true},
		{"kode asing", []string{"tiktok"}, false},
		{"ganda", []string{YouTube, YouTube}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ps []TrendProvider
			for _, c := range tt.codes {
				ps = append(ps, fake{name: c})
			}
			if _, err := NewRegistry(ps...); (err == nil) != tt.ok {
				t.Fatalf("err = %v, ok = %v", err, tt.ok)
			}
		})
	}
}

func TestRegistryGet(t *testing.T) {
	r, err := NewRegistry(fake{name: YouTube}, fake{name: Wikipedia})
	if err != nil {
		t.Fatal(err)
	}
	p, err := r.Get(Wikipedia)
	if err != nil || p.Name() != Wikipedia {
		t.Fatalf("Get(wikipedia) = %v, %v", p, err)
	}
	if _, err := r.Get(GoogleTrends); !errors.Is(err, ErrUnknownProvider) {
		t.Fatalf("err = %v, want ErrUnknownProvider", err)
	}
}
