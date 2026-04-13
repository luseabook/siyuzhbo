package repository

import (
	"context"
	"errors"
	"testing"

	apiModels "live-commerce-tenant/api/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSyncDynamicGroupWithTx_DoesNotCommitTransaction(t *testing.T) {
	tx := &mockTx{
		execFn: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
			return pgconn.NewCommandTag("UPDATE 1"), nil
		},
		queryFn: func(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
			return &mockRows{rows: [][]any{{"member-1"}}}, nil
		},
		queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
			return mockRow{values: []any{int64(1)}}
		},
		commitFn: func(ctx context.Context) error {
			return errors.New("unexpected commit")
		},
	}

	repo := &UserGroupRepository{}
	group := &apiModels.UserGroup{
		ID:         "group-1",
		Type:       "dynamic",
		Conditions: []apiModels.GroupCondition{{Type: apiModels.GroupConditionOrderCount, Operator: apiModels.GroupOperatorGT, Value: 0}},
	}

	affected, err := repo.SyncDynamicGroupWithTx(context.Background(), tx, "tenant_test", group)
	if err != nil {
		t.Fatalf("expected helper to leave commit to caller, got error: %v", err)
	}
	if affected != 1 {
		t.Fatalf("expected 1 affected member, got %d", affected)
	}
	if tx.commitCalls != 0 {
		t.Fatalf("expected helper not to commit transaction, got %d commits", tx.commitCalls)
	}
}
