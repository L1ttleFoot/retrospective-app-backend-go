package users_repository

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

type fakeGuestRow struct {
	id          string
	displayName string
}

func (r *fakeGuestRow) Scan(dest ...any) error {
	if len(dest) != 2 {
		return fmt.Errorf("expected 2 destinations, got %d", len(dest))
	}
	*dest[0].(*string) = r.id
	*dest[1].(*string) = r.displayName
	return nil
}

type fakeGuestPool struct {
	query string
	args  []any
	row   pgx.Row
}

func (f *fakeGuestPool) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return nil, nil
}

func (f *fakeGuestPool) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	f.query = sql
	f.args = args
	return f.row
}

func (f *fakeGuestPool) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (f *fakeGuestPool) SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults {
	return nil
}

func (f *fakeGuestPool) Begin(ctx context.Context) (pgx.Tx, error) {
	return nil, nil
}

func TestUsersRepository_CreateGuest(t *testing.T) {
	pool := &fakeGuestPool{
		row: &fakeGuestRow{id: "g1", displayName: "Аня"},
	}
	repository := NewUsersRepository(pool)

	user, err := repository.CreateGuest(context.Background(), "Аня")
	require.NoError(t, err)
	require.Equal(t, "g1", user.ID)
	require.Equal(t, "Аня", user.DisplayName)
	require.True(t, user.IsGuest)
	require.Equal(t, []string{"USER"}, user.Roles)
	require.Contains(t, pool.query, "display_name")
	require.Contains(t, pool.query, "is_guest")
	require.Contains(t, pool.query, "TRUE")
	require.Contains(t, pool.query, "user_roles")
	require.Contains(t, pool.query, "roles.role = 'USER'")
	require.Len(t, pool.args, 1)
	require.Equal(t, "Аня", pool.args[0])
}
