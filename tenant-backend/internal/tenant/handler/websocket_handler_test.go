package handler

import (
	"context"
	"strings"
	"testing"

	"live-commerce-tenant/pkg/database"

	"github.com/golang-jwt/jwt/v5"
)

type stubJWTSecretProvider struct {
	operatorSecret string
	userSecret     string
}

func (p stubJWTSecretProvider) GetOperatorSecret(_ context.Context, _ string) string {
	return p.operatorSecret
}

func (p stubJWTSecretProvider) GetUserSecret(_ context.Context, _ string) string {
	return p.userSecret
}

func signTestHMACToken(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}
	return signed
}

func TestBuildMemberProfileQueryUsesSanitizedSchemaAndCoalesce(t *testing.T) {
	schema := database.GetSchemaName("550e8400-e29b-41d4-a716-446655440000")
	query := buildMemberProfileQuery(schema)

	wantTable := "FROM tenant_550e8400_e29b_41d4_a716_446655440000.members WHERE id = $1"
	if !strings.Contains(query, wantTable) {
		t.Fatalf("query = %q, want substring %q", query, wantTable)
	}
	if !strings.Contains(query, "COALESCE(NULLIF(TRIM(nickname), ''), '用户')") {
		t.Fatalf("query = %q, want COALESCE nickname fallback", query)
	}
	if !strings.Contains(query, "COALESCE(avatar, '')") {
		t.Fatalf("query = %q, want COALESCE avatar fallback", query)
	}
}

func TestWebSocketHandlerParseUserFromToken(t *testing.T) {
	const (
		staticSecret  = "static-secret"
		dynamicSecret = "dynamic-secret"
		tenantUUID    = "550e8400-e29b-41d4-a716-446655440000"
		tenantNorm    = "550e8400_e29b_41d4_a716_446655440000"
	)

	t.Run("static secret with empty avatar returns real nickname", func(t *testing.T) {
		h := NewWebSocketHandler(nil, nil, nil, staticSecret, nil)
		h.memberLookup = func(_ context.Context, tenantID, userID string) (string, string) {
			if tenantID != tenantUUID || userID != "member-1" {
				t.Fatalf("unexpected lookup args: tenantID=%q userID=%q", tenantID, userID)
			}
			return "小橘猫", ""
		}

		token := signTestHMACToken(t, staticSecret, jwt.MapClaims{
			"user_id":   "member-1",
			"tenant_id": tenantUUID,
		})

		gotID, gotNick, gotAvatar := h.parseUserFromToken(context.Background(), token, tenantUUID)
		if gotID != "member-1" || gotNick != "小橘猫" || gotAvatar != "" {
			t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)", gotID, gotNick, gotAvatar, "member-1", "小橘猫", "")
		}
	})

	t.Run("dynamic secret provider overrides static secret", func(t *testing.T) {
		h := NewWebSocketHandler(nil, nil, nil, staticSecret, nil)
		h.SetJWTSecretProvider(stubJWTSecretProvider{userSecret: dynamicSecret})
		h.memberLookup = func(_ context.Context, _, _ string) (string, string) {
			return "阿花", "https://example.com/a.png"
		}

		token := signTestHMACToken(t, dynamicSecret, jwt.MapClaims{
			"user_id":   "member-2",
			"tenant_id": tenantUUID,
		})

		gotID, gotNick, gotAvatar := h.parseUserFromToken(context.Background(), token, tenantUUID)
		if gotID != "member-2" || gotNick != "阿花" || gotAvatar != "https://example.com/a.png" {
			t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)", gotID, gotNick, gotAvatar, "member-2", "阿花", "https://example.com/a.png")
		}
	})

	t.Run("tenant mismatch is rejected", func(t *testing.T) {
		called := false
		h := NewWebSocketHandler(nil, nil, nil, staticSecret, nil)
		h.memberLookup = func(_ context.Context, _, _ string) (string, string) {
			called = true
			return "越权用户", ""
		}

		token := signTestHMACToken(t, staticSecret, jwt.MapClaims{
			"user_id":   "member-3",
			"tenant_id": "other-tenant",
		})

		gotID, gotNick, gotAvatar := h.parseUserFromToken(context.Background(), token, tenantUUID)
		if gotID != "" || gotNick != "" || gotAvatar != "" {
			t.Fatalf("got (%q, %q, %q), want empty triple", gotID, gotNick, gotAvatar)
		}
		if called {
			t.Fatal("memberLookup must not be called on tenant mismatch")
		}
	})

	t.Run("hyphenated tenant matches underscore-normalized JWT claim", func(t *testing.T) {
		h := NewWebSocketHandler(nil, nil, nil, staticSecret, nil)
		h.memberLookup = func(_ context.Context, _, _ string) (string, string) {
			return "小白", ""
		}

		token := signTestHMACToken(t, staticSecret, jwt.MapClaims{
			"user_id":   "member-4",
			"tenant_id": tenantNorm,
		})

		gotID, gotNick, gotAvatar := h.parseUserFromToken(context.Background(), token, tenantUUID)
		if gotID != "member-4" || gotNick != "小白" || gotAvatar != "" {
			t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)", gotID, gotNick, gotAvatar, "member-4", "小白", "")
		}
	})

	t.Run("blank or whitespace nickname falls back to default", func(t *testing.T) {
		h := NewWebSocketHandler(nil, nil, nil, staticSecret, nil)
		h.memberLookup = func(_ context.Context, _, _ string) (string, string) {
			return "   \t ", "https://example.com/b.png"
		}

		token := signTestHMACToken(t, staticSecret, jwt.MapClaims{
			"user_id":   "member-5",
			"tenant_id": tenantUUID,
		})

		gotID, gotNick, gotAvatar := h.parseUserFromToken(context.Background(), token, tenantUUID)
		if gotID != "member-5" || gotNick != "用户" || gotAvatar != "https://example.com/b.png" {
			t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)", gotID, gotNick, gotAvatar, "member-5", "用户", "https://example.com/b.png")
		}
	})

	t.Run("invalid token returns empty userID", func(t *testing.T) {
		h := NewWebSocketHandler(nil, nil, nil, staticSecret, nil)
		gotID, gotNick, gotAvatar := h.parseUserFromToken(context.Background(), "not-a-jwt", tenantUUID)
		if gotID != "" || gotNick != "" || gotAvatar != "" {
			t.Fatalf("got (%q, %q, %q), want empty triple", gotID, gotNick, gotAvatar)
		}
	})

	t.Run("non-HMAC alg token is rejected", func(t *testing.T) {
		h := NewWebSocketHandler(nil, nil, nil, staticSecret, nil)
		token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
			"user_id":   "member-6",
			"tenant_id": tenantUUID,
		})
		signed, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
		if err != nil {
			t.Fatalf("failed to sign none-alg token: %v", err)
		}

		gotID, gotNick, gotAvatar := h.parseUserFromToken(context.Background(), signed, tenantUUID)
		if gotID != "" || gotNick != "" || gotAvatar != "" {
			t.Fatalf("got (%q, %q, %q), want empty triple", gotID, gotNick, gotAvatar)
		}
	})
}
