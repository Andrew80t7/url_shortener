package repository

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsShortKeyConflict(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "short key constraint", err: &pgconn.PgError{Code: "23505", ConstraintName: shortKeyUniqueConstraint}, want: true},
		{name: "another unique constraint", err: &pgconn.PgError{Code: "23505", ConstraintName: "another_key"}, want: false},
		{name: "another PostgreSQL error", err: &pgconn.PgError{Code: "23503", ConstraintName: shortKeyUniqueConstraint}, want: false},
		{name: "wrapped", err: errors.Join(errors.New("create failed"), &pgconn.PgError{Code: "23505", ConstraintName: shortKeyUniqueConstraint}), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isShortKeyConflict(tt.err); got != tt.want {
				t.Fatalf("isShortKeyConflict() = %v, want %v", got, tt.want)
			}
		})
	}
}
