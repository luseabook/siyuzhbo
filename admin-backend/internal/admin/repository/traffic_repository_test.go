package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type mockTrafficTx struct {
	execFn      func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	commitFn    func(ctx context.Context) error
	commitCalls int
}

func (m *mockTrafficTx) Begin(context.Context) (pgx.Tx, error) {
	return nil, fmt.Errorf("unexpected Begin call")
}

func (m *mockTrafficTx) Commit(ctx context.Context) error {
	m.commitCalls++
	if m.commitFn != nil {
		return m.commitFn(ctx)
	}
	return nil
}

func (m *mockTrafficTx) Rollback(context.Context) error { return nil }

func (m *mockTrafficTx) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, fmt.Errorf("unexpected CopyFrom call")
}

func (m *mockTrafficTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults { return nil }
func (m *mockTrafficTx) LargeObjects() pgx.LargeObjects                         { return pgx.LargeObjects{} }

func (m *mockTrafficTx) Prepare(context.Context, string, string) (*pgconn.StatementDescription, error) {
	return nil, fmt.Errorf("unexpected Prepare call")
}

func (m *mockTrafficTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if m.execFn != nil {
		return m.execFn(ctx, sql, args...)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (m *mockTrafficTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, fmt.Errorf("unexpected Query call")
}

func (m *mockTrafficTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (m *mockTrafficTx) Conn() *pgx.Conn { return nil }

func TestDeleteTrafficPurchaseLogWithTx_DoesNotCommitTransaction(t *testing.T) {
	tx := &mockTrafficTx{
		execFn: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
			return pgconn.NewCommandTag("DELETE 1"), nil
		},
		commitFn: func(ctx context.Context) error {
			return errors.New("unexpected commit")
		},
	}

	repo := &TrafficRepository{}
	if err := repo.DeleteTrafficPurchaseLogWithTx(context.Background(), tx, "log-1", 12.5); err != nil {
		t.Fatalf("expected helper to leave commit to caller, got error: %v", err)
	}
	if tx.commitCalls != 0 {
		t.Fatalf("expected helper not to commit transaction, got %d commits", tx.commitCalls)
	}
}
