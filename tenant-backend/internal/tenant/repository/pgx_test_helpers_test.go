package repository

import (
	"context"
	"fmt"
	"reflect"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type mockTx struct {
	execFn      func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	queryFn     func(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	queryRowFn  func(ctx context.Context, sql string, args ...any) pgx.Row
	commitFn    func(ctx context.Context) error
	rollbackFn  func(ctx context.Context) error
	commitCalls int
}

func (m *mockTx) Begin(context.Context) (pgx.Tx, error) {
	return nil, fmt.Errorf("unexpected Begin call")
}

func (m *mockTx) Commit(ctx context.Context) error {
	m.commitCalls++
	if m.commitFn != nil {
		return m.commitFn(ctx)
	}
	return nil
}

func (m *mockTx) Rollback(ctx context.Context) error {
	if m.rollbackFn != nil {
		return m.rollbackFn(ctx)
	}
	return nil
}

func (m *mockTx) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, fmt.Errorf("unexpected CopyFrom call")
}

func (m *mockTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults {
	return nil
}

func (m *mockTx) LargeObjects() pgx.LargeObjects {
	return pgx.LargeObjects{}
}

func (m *mockTx) Prepare(context.Context, string, string) (*pgconn.StatementDescription, error) {
	return nil, fmt.Errorf("unexpected Prepare call")
}

func (m *mockTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if m.execFn != nil {
		return m.execFn(ctx, sql, args...)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (m *mockTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if m.queryFn != nil {
		return m.queryFn(ctx, sql, args...)
	}
	return &mockRows{}, nil
}

func (m *mockTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if m.queryRowFn != nil {
		return m.queryRowFn(ctx, sql, args...)
	}
	return mockRow{}
}

func (m *mockTx) Conn() *pgx.Conn {
	return nil
}

type mockRows struct {
	rows   [][]any
	index  int
	closed bool
	err    error
}

func (r *mockRows) Close() {
	r.closed = true
}

func (r *mockRows) Err() error {
	return r.err
}

func (r *mockRows) CommandTag() pgconn.CommandTag {
	return pgconn.NewCommandTag("SELECT 1")
}

func (r *mockRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

func (r *mockRows) Next() bool {
	if r.index >= len(r.rows) {
		r.closed = true
		return false
	}
	r.index++
	return true
}

func (r *mockRows) Scan(dest ...any) error {
	if r.index == 0 || r.index > len(r.rows) {
		return fmt.Errorf("scan called without active row")
	}
	return assignRowValues(r.rows[r.index-1], dest...)
}

func (r *mockRows) Values() ([]any, error) {
	if r.index == 0 || r.index > len(r.rows) {
		return nil, fmt.Errorf("values called without active row")
	}
	return r.rows[r.index-1], nil
}

func (r *mockRows) RawValues() [][]byte {
	return nil
}

func (r *mockRows) Conn() *pgx.Conn {
	return nil
}

type mockRow struct {
	values []any
	err    error
}

func (r mockRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	return assignRowValues(r.values, dest...)
}

func assignRowValues(values []any, dest ...any) error {
	if len(values) != len(dest) {
		return fmt.Errorf("got %d values for %d destinations", len(values), len(dest))
	}

	for i, target := range dest {
		if target == nil {
			continue
		}

		targetValue := reflect.ValueOf(target)
		if targetValue.Kind() != reflect.Pointer || targetValue.IsNil() {
			return fmt.Errorf("destination %d must be a non-nil pointer", i)
		}

		sourceValue := reflect.ValueOf(values[i])
		if !sourceValue.IsValid() {
			targetValue.Elem().Set(reflect.Zero(targetValue.Elem().Type()))
			continue
		}

		if sourceValue.Type().AssignableTo(targetValue.Elem().Type()) {
			targetValue.Elem().Set(sourceValue)
			continue
		}

		if sourceValue.Type().ConvertibleTo(targetValue.Elem().Type()) {
			targetValue.Elem().Set(sourceValue.Convert(targetValue.Elem().Type()))
			continue
		}

		return fmt.Errorf("cannot assign %T to %T", values[i], target)
	}

	return nil
}
