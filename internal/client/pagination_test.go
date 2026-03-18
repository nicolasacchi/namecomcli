package client

import "testing"

func TestPageParams_Query(t *testing.T) {
	tests := []struct {
		name string
		p    PageParams
		want string
	}{
		{"zero values", PageParams{0, 0}, ""},
		{"page only", PageParams{Page: 3}, "?page=3"},
		{"per-page only", PageParams{PerPage: 50}, "?perPage=50"},
		{"both", PageParams{Page: 2, PerPage: 100}, "?perPage=100&page=2"},
		{"page 1", PageParams{Page: 1, PerPage: 25}, "?perPage=25&page=1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.p.Query()
			if got != tt.want {
				t.Errorf("PageParams%+v.Query() = %q, want %q", tt.p, got, tt.want)
			}
		})
	}
}
