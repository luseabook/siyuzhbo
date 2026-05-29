package router

import "testing"

func TestIsLargeUploadRequestPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "operator image upload", path: "/api/v1/operator/upload/image", want: true},
		{name: "operator upload collection", path: "/api/v1/operator/upload", want: true},
		{name: "user image upload", path: "/api/v1/upload/image", want: true},
		{name: "normal operator api", path: "/api/v1/operator/products/demo-product-001/commission", want: false},
		{name: "similar prefix is not upload", path: "/api/v1/operator/uploaded/image", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isLargeUploadRequestPath(tt.path); got != tt.want {
				t.Fatalf("isLargeUploadRequestPath(%q)=%v want=%v", tt.path, got, tt.want)
			}
		})
	}
}
