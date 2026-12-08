package core_errors

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestFromPG(t *testing.T) {
	other := errors.New("boom")

	tests := []struct {
		name string
		err  error
		want error
	}{
		{"nil", nil, nil},
		{"no rows", fmt.Errorf("scan error: %w", pgx.ErrNoRows), ErrNotFound},
		{"unique violation", &pgconn.PgError{Code: "23505"}, ErrConflict},
		{"foreign key violation", &pgconn.PgError{Code: "23503"}, ErrInvalidArgument},
		{"other postgres error", &pgconn.PgError{Code: "42P01"}, nil},
		{"other error", other, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FromPG(tt.err)

			switch {
			case tt.err == nil && got != nil:
				t.Fatalf("FromPG(nil) = %v, want nil", got)
			case tt.want != nil && !errors.Is(got, tt.want):
				t.Fatalf("FromPG(%v) = %v, want ошибку %v", tt.err, got, tt.want)
			case tt.want != nil && !errors.Is(got, tt.err):
				t.Fatalf("FromPG(%v) = %v, причина потеряна из цепочки", tt.err, got)
			case tt.want == nil && tt.err != nil && got != tt.err:
				t.Fatalf("FromPG(%v) = %v, want исходную ошибку без изменений", tt.err, got)
			}
		})
	}
}
