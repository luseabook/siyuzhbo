package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func withTempWorkingDir(t *testing.T) {
	t.Helper()

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("chdir temp: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldDir); err != nil {
			t.Fatalf("restore wd: %v", err)
		}
	})
}

func newUploadImageRequest(t *testing.T, url string) (*http.Request, string) {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "test.jpg")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte("fake-image-content")); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	return req, writer.FormDataContentType()
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()

	var payload map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode body: %v, raw=%s", err, rec.Body.String())
	}
	return payload
}

func TestUploadImageRejectsTraversalCategory(t *testing.T) {
	withTempWorkingDir(t)

	e := echo.New()
	req, _ := newUploadImageRequest(t, "/upload/image?category=../../x")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := NewUploadHandler(nil)
	if err := h.UploadImage(c); err != nil {
		t.Fatalf("upload image returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	body := decodeBody(t, rec)
	if msg, _ := body["message"].(string); !strings.Contains(msg, "invalid category") {
		t.Fatalf("unexpected message: %v", body["message"])
	}
}

func TestUploadImageAcceptsWhitelistedCategory(t *testing.T) {
	withTempWorkingDir(t)

	e := echo.New()
	req, _ := newUploadImageRequest(t, "/upload/image?category=common")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := NewUploadHandler(nil)
	if err := h.UploadImage(c); err != nil {
		t.Fatalf("upload image returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	body := decodeBody(t, rec)
	code := int(body["code"].(float64))
	if code != 0 {
		t.Fatalf("code=%d want=0 body=%s", code, rec.Body.String())
	}
	data := body["data"].(map[string]interface{})
	url := data["url"].(string)
	if !strings.HasPrefix(url, "/uploads/images/common/") {
		t.Fatalf("url=%q should start with /uploads/images/common/", url)
	}

	localPath, err := ResolveUploadURLPath(url)
	if err != nil {
		t.Fatalf("resolve upload url path: %v", err)
	}
	if _, err := os.Stat(localPath); err != nil {
		t.Fatalf("uploaded file not found: %v", err)
	}
}

func TestUploadImageAcceptsCoverCategory(t *testing.T) {
	withTempWorkingDir(t)

	e := echo.New()
	req, _ := newUploadImageRequest(t, "/upload/image?category=cover")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := NewUploadHandler(nil)
	if err := h.UploadImage(c); err != nil {
		t.Fatalf("upload image returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	body := decodeBody(t, rec)
	code := int(body["code"].(float64))
	if code != 0 {
		t.Fatalf("code=%d want=0 body=%s", code, rec.Body.String())
	}
	data := body["data"].(map[string]interface{})
	url := data["url"].(string)
	if !strings.HasPrefix(url, "/uploads/images/cover/") {
		t.Fatalf("url=%q should start with /uploads/images/cover/", url)
	}
}

func TestNormalizeUploadCategoryAcceptsImagesPrefix(t *testing.T) {
	got, err := NormalizeUploadCategory("images/cover", "images")
	if err != nil {
		t.Fatalf("NormalizeUploadCategory returned error: %v", err)
	}
	if got != "cover" {
		t.Fatalf("category=%q want=%q", got, "cover")
	}
}

func TestListImagesRejectsInvalidCategory(t *testing.T) {
	withTempWorkingDir(t)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/upload/images?category=../../x", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := NewUploadHandler(nil)
	if err := h.ListImages(c); err != nil {
		t.Fatalf("list images returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	body := decodeBody(t, rec)
	if msg, _ := body["message"].(string); !strings.Contains(msg, "invalid category") {
		t.Fatalf("unexpected message: %v", body["message"])
	}
}

func TestDeleteFileRejectsOutsideStorage(t *testing.T) {
	withTempWorkingDir(t)

	e := echo.New()
	req := httptest.NewRequest(http.MethodDelete, "/upload/file", strings.NewReader(`{"url":"/uploads/../../outside.txt"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := NewUploadHandler(nil)
	if err := h.DeleteFile(c); err != nil {
		t.Fatalf("delete file returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	body := decodeBody(t, rec)
	if msg, _ := body["message"].(string); !strings.Contains(msg, "invalid file path") {
		t.Fatalf("unexpected message: %v", body["message"])
	}
}

func TestDeleteFileDeletesInsideStorage(t *testing.T) {
	withTempWorkingDir(t)

	targetDir := filepath.Join("storage", "uploads", "images", "common", "2026", "01", "01")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	targetFile := filepath.Join(targetDir, "to-delete.jpg")
	if err := os.WriteFile(targetFile, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodDelete, "/upload/file", strings.NewReader(`{"url":"/uploads/images/common/2026/01/01/to-delete.jpg"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := NewUploadHandler(nil)
	if err := h.DeleteFile(c); err != nil {
		t.Fatalf("delete file returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if _, err := os.Stat(targetFile); !os.IsNotExist(err) {
		t.Fatalf("expected file removed, stat err=%v", err)
	}
}
