package handler

import (
	"context"
	"testing"
)

func TestResolveCommentUserInfo(t *testing.T) {
	t.Run("empty context nickname and avatar loads real profile", func(t *testing.T) {
		called := false
		nick, avatar := resolveCommentUserInfo(
			context.Background(),
			"tenant-a",
			"member-1",
			"",
			"",
			func(_ context.Context, tenantID, memberID string) (string, string) {
				called = true
				if tenantID != "tenant-a" || memberID != "member-1" {
					t.Fatalf("unexpected lookup args: %q, %q", tenantID, memberID)
				}
				return "可乐", "https://example.com/cola.png"
			},
		)
		if !called {
			t.Fatal("expected lookup to be called")
		}
		if nick != "可乐" || avatar != "https://example.com/cola.png" {
			t.Fatalf("got (%q, %q), want (%q, %q)", nick, avatar, "可乐", "https://example.com/cola.png")
		}
	})

	t.Run("default context nickname triggers lookup replacement", func(t *testing.T) {
		nick, avatar := resolveCommentUserInfo(
			context.Background(),
			"tenant-a",
			"member-2",
			"用户",
			"https://example.com/existing.png",
			func(_ context.Context, _, _ string) (string, string) {
				return "布丁", "https://example.com/new.png"
			},
		)
		if nick != "布丁" || avatar != "https://example.com/existing.png" {
			t.Fatalf("got (%q, %q), want (%q, %q)", nick, avatar, "布丁", "https://example.com/existing.png")
		}
	})

	t.Run("empty avatar still preserves real nickname", func(t *testing.T) {
		nick, avatar := resolveCommentUserInfo(
			context.Background(),
			"tenant-a",
			"member-3",
			"",
			"",
			func(_ context.Context, _, _ string) (string, string) {
				return "团子", ""
			},
		)
		if nick != "团子" || avatar != "" {
			t.Fatalf("got (%q, %q), want (%q, %q)", nick, avatar, "团子", "")
		}
	})

	t.Run("anonymous user skips lookup and defaults to 用户", func(t *testing.T) {
		called := false
		nick, avatar := resolveCommentUserInfo(
			context.Background(),
			"tenant-a",
			"anonymous",
			"",
			"",
			func(_ context.Context, _, _ string) (string, string) {
				called = true
				return "不应调用", ""
			},
		)
		if called {
			t.Fatal("lookup must not be called for anonymous user")
		}
		if nick != "用户" || avatar != "" {
			t.Fatalf("got (%q, %q), want (%q, %q)", nick, avatar, "用户", "")
		}
	})
}
