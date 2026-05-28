package service

import "testing"

func TestResolveMiniProgramTestConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		storedAppID  string
		storedSecret string
		inputAppID   string
		inputSecret  string
		wantAppID    string
		wantSecret   string
	}{
		{
			name:         "uses current form values before saved config",
			storedAppID:  "wx_saved_old",
			storedSecret: "saved-secret",
			inputAppID:   " wx_current_new ",
			inputSecret:  " current-secret ",
			wantAppID:    "wx_current_new",
			wantSecret:   "current-secret",
		},
		{
			name:         "falls back to saved secret when form secret is empty",
			storedAppID:  "wx_saved",
			storedSecret: "saved-secret",
			inputAppID:   "wx_current",
			inputSecret:  "",
			wantAppID:    "wx_current",
			wantSecret:   "saved-secret",
		},
		{
			name:         "uses saved config when form is empty",
			storedAppID:  "wx_saved",
			storedSecret: "saved-secret",
			inputAppID:   "",
			inputSecret:  "",
			wantAppID:    "wx_saved",
			wantSecret:   "saved-secret",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotAppID, gotSecret := resolveMiniProgramTestConfig(
				tt.storedAppID,
				tt.storedSecret,
				tt.inputAppID,
				tt.inputSecret,
			)

			if gotAppID != tt.wantAppID || gotSecret != tt.wantSecret {
				t.Fatalf("resolveMiniProgramTestConfig() = (%q, %q), want (%q, %q)", gotAppID, gotSecret, tt.wantAppID, tt.wantSecret)
			}
		})
	}
}
