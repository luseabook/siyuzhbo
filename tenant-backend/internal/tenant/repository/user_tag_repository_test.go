package repository

import (
	"context"
	"errors"
	"testing"

	apiModels "live-commerce-tenant/api/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestExecuteAutoTagRuleWithTx_NoMatchesDoesNotCommitTransaction(t *testing.T) {
	tx := &mockTx{
		execFn: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
			return pgconn.NewCommandTag("UPDATE 1"), nil
		},
		queryFn: func(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
			return &mockRows{}, nil
		},
		commitFn: func(ctx context.Context) error {
			return errors.New("unexpected commit")
		},
	}

	repo := &UserTagRepository{}
	rule := &apiModels.AutoTagRule{
		ID:         "rule-1",
		TagID:      "tag-1",
		Conditions: []apiModels.AutoTagRuleCondition{{Type: apiModels.AutoTagConditionOrderCount, Operator: apiModels.AutoTagOperatorGT, Value: 0}},
	}

	affected, err := repo.ExecuteAutoTagRuleWithTx(context.Background(), tx, "tenant_test", rule)
	if err != nil {
		t.Fatalf("expected helper to leave commit to caller, got error: %v", err)
	}
	if affected != 0 {
		t.Fatalf("expected no affected members, got %d", affected)
	}
	if tx.commitCalls != 0 {
		t.Fatalf("expected helper not to commit transaction, got %d commits", tx.commitCalls)
	}
}
