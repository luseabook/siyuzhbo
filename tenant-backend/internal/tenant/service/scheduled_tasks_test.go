package service

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

func TestCancelExpiredOrdersUsesCanonicalOrderStatus(t *testing.T) {
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "scheduled_tasks.go", nil, 0)
	if err != nil {
		t.Fatalf("parse scheduled_tasks.go: %v", err)
	}

	var literals []string
	ast.Inspect(file, func(node ast.Node) bool {
		fn, ok := node.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "cancelExpiredOrders" {
			return true
		}

		ast.Inspect(fn.Body, func(inner ast.Node) bool {
			literal, ok := inner.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatalf("unquote literal %s: %v", literal.Value, err)
			}
			literals = append(literals, value)
			return true
		})
		return false
	})

	if len(literals) == 0 {
		t.Fatal("cancelExpiredOrders function was not found or has no string literals")
	}

	for _, literal := range literals {
		if literal == "pay_status = ? AND created_at < ?" {
			t.Fatal("cancelExpiredOrders must use canonical orders.status, not legacy pay_status")
		}
	}

	foundCanonicalFilter := false
	for _, literal := range literals {
		if literal == "status = ? AND created_at < ?" {
			foundCanonicalFilter = true
			break
		}
	}
	if !foundCanonicalFilter {
		t.Fatal("cancelExpiredOrders must filter unpaid orders with status = pending")
	}
}
