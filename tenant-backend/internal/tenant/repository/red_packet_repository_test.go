package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestClaimWithTx_DoesNotCommitTransaction(t *testing.T) {
	claimedAt := time.Now()
	tx := &mockTx{
		execFn: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
			return pgconn.NewCommandTag("UPDATE 1"), nil
		},
		queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
			switch {
			case strings.Contains(sql, "RETURNING remain_num"):
				return mockRow{values: []any{0}}
			case strings.Contains(sql, "RETURNING id, claimed_at"):
				return mockRow{values: []any{"claim-1", claimedAt}}
			default:
				return mockRow{err: errors.New("unexpected query")}
			}
		},
		commitFn: func(ctx context.Context) error {
			return errors.New("unexpected commit")
		},
	}

	repo := &RedPacketRepository{}
	claim, err := repo.ClaimWithTx(context.Background(), tx, "tenant_test", "packet-1", "member-1", 8.8)
	if err != nil {
		t.Fatalf("expected helper to leave commit to caller, got error: %v", err)
	}
	if claim.ID != "claim-1" {
		t.Fatalf("expected claim ID to be populated, got %q", claim.ID)
	}
	if tx.commitCalls != 0 {
		t.Fatalf("expected helper not to commit transaction, got %d commits", tx.commitCalls)
	}
}
