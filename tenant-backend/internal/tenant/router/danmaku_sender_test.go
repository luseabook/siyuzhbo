package router

import "testing"

func TestResolveDanmakuSenderInfo(t *testing.T) {
	tests := []struct {
		name           string
		cachedNickname string
		cachedAvatar   string
		dbNickname     string
		dbAvatar       string
		wantNickname   string
		wantAvatar     string
	}{
		{
			name:           "refreshes cached default nickname with db nickname",
			cachedNickname: "用户",
			cachedAvatar:   "",
			dbNickname:     "奶糖",
			dbAvatar:       "https://example.com/nt.png",
			wantNickname:   "奶糖",
			wantAvatar:     "https://example.com/nt.png",
		},
		{
			name:           "refreshes old cached nickname with updated db nickname",
			cachedNickname: "旧名字",
			cachedAvatar:   "https://example.com/old.png",
			dbNickname:     "新名字",
			dbAvatar:       "https://example.com/new.png",
			wantNickname:   "新名字",
			wantAvatar:     "https://example.com/new.png",
		},
		{
			name:           "keeps cached real nickname when db lookup falls back to default",
			cachedNickname: "豆沙",
			cachedAvatar:   "https://example.com/ds.png",
			dbNickname:     "用户",
			dbAvatar:       "",
			wantNickname:   "豆沙",
			wantAvatar:     "https://example.com/ds.png",
		},
		{
			name:           "falls back to default when both are blank",
			cachedNickname: "   ",
			cachedAvatar:   "  ",
			dbNickname:     "",
			dbAvatar:       "",
			wantNickname:   "用户",
			wantAvatar:     "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotNick, gotAvatar := resolveDanmakuSenderInfo(
				tc.cachedNickname,
				tc.cachedAvatar,
				tc.dbNickname,
				tc.dbAvatar,
			)
			if gotNick != tc.wantNickname || gotAvatar != tc.wantAvatar {
				t.Fatalf(
					"resolveDanmakuSenderInfo() = (%q, %q), want (%q, %q)",
					gotNick, gotAvatar, tc.wantNickname, tc.wantAvatar,
				)
			}
		})
	}
}
