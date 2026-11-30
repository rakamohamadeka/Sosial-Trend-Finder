package provider

import (
	"errors"
	"fmt"
)

// ErrUnknownProvider berarti tidak ada provider terdaftar untuk kode platform tersebut.
var ErrUnknownProvider = errors.New("unknown provider")

// Registry memilih provider berdasarkan kode platform. Hanya dibaca setelah dibuat.
type Registry map[string]TrendProvider

// NewRegistry menolak kode di luar seed platforms dan provider ganda.
func NewRegistry(providers ...TrendProvider) (Registry, error) {
	r := make(Registry, len(providers))
	for _, p := range providers {
		name := p.Name()
		switch name {
		case YouTube, Wikipedia, GoogleTrends:
		default:
			return nil, fmt.Errorf("register %q: %w", name, ErrUnknownProvider)
		}
		if _, ok := r[name]; ok {
			return nil, fmt.Errorf("register %q: duplicate provider", name)
		}
		r[name] = p
	}
	return r, nil
}

// Get mengembalikan provider untuk kode platform.
func (r Registry) Get(name string) (TrendProvider, error) {
	p, ok := r[name]
	if !ok {
		return nil, fmt.Errorf("get %q: %w", name, ErrUnknownProvider)
	}
	return p, nil
}
