/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package assembly

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/antihax/optional"
	. "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go/models"
)

// API client unit tests (use a local test server, do not require a cloud connection)

func newTestClient(t *testing.T, handler http.HandlerFunc) *APIClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	cfg := NewConfiguration()
	cfg.BasePath = server.URL + "/v1.0"
	return NewAPIClient(cfg)
}

func tempInputFile(t *testing.T, name, content string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func readResult(t *testing.T, f *os.File) string {
	t.Helper()
	defer os.Remove(f.Name())
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAssembleDocumentDirectSendsTemplateAndData(t *testing.T) {
	var fileName, fileContent, reportData string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.Method != http.MethodPut || r.URL.Path != "/v1.0/assembly/assemble" || query.Get("saveFormat") != "pdf" || query.Get("culture") != "de-DE" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("parse form: %v", err)
		}
		reportData = r.FormValue("reportData")
		// the template must be sent as the "template" field under its own name, so the service knows its format
		if f, h, err := r.FormFile("template"); err == nil {
			b, _ := io.ReadAll(f)
			fileName, fileContent = h.Filename, string(b)
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write([]byte("%PDF-assembled"))
	})

	result, _, err := client.AssembleApi.AssembleDocumentDirect(context.Background(), "pdf", tempInputFile(t, "report.docx", "docx content"), `{"a":1}`,
		&AssembleApiAssembleDocumentDirectOpts{Culture: optional.NewString("de-DE")})
	if err != nil {
		t.Fatal(err)
	}
	if content := readResult(t, result); content != "%PDF-assembled" {
		t.Errorf("unexpected result %q", content)
	}
	if fileName != "report.docx" || fileContent != "docx content" {
		t.Errorf("unexpected template %q %q", fileName, fileContent)
	}
	if reportData != `{"a":1}` {
		t.Errorf("unexpected report data %q", reportData)
	}
}

func TestAssembleDocumentDirectWithoutCulture(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.URL.Query()["culture"]; ok {
			t.Errorf("culture must not be sent when it is not set: %s", r.URL)
		}
		w.Write([]byte("%PDF"))
	})

	result, _, err := client.AssembleApi.AssembleDocumentDirect(context.Background(), "pdf", tempInputFile(t, "report.docx", "docx content"), "{}", nil)
	if err != nil {
		t.Fatal(err)
	}
	readResult(t, result)
}

func TestAssembleDocumentBody(t *testing.T) {
	var body map[string]interface{}
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1.0/assembly/assemble" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"name":"report.pdf","size":10,"path":"out/report.pdf"}`))
	})

	options := AssembleOptions{
		TemplateFileInfo: &TemplateFileInfo{FilePath: "templates/a.docx"},
		SaveFormat:       "pdf",
		ReportData:       `{"a":1}`,
		OutputPath:       "out/report.pdf",
		Culture:          "en-GB",
	}
	result, _, err := client.AssembleApi.AssembleDocument(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	if content := readResult(t, result); !strings.Contains(content, "out/report.pdf") {
		t.Errorf("unexpected result %q", content)
	}
	info, _ := body["TemplateFileInfo"].(map[string]interface{})
	if info["FilePath"] != "templates/a.docx" || body["SaveFormat"] != "pdf" || body["ReportData"] != `{"a":1}` ||
		body["OutputPath"] != "out/report.pdf" || body["Culture"] != "en-GB" {
		t.Errorf("unexpected request body %v", body)
	}
}

func TestUnsetAssembleOptionsAreNotSerialized(t *testing.T) {
	b, err := json.Marshal(AssembleOptions{SaveFormat: "pdf"})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"SaveFormat":"pdf"}` {
		t.Errorf("unexpected json %s", b)
	}
}

func TestDefaultBasePath(t *testing.T) {
	// The SDK must call the production API of the product by default
	if path := NewConfiguration().BasePath; path != "https://api.groupdocs.cloud/v1.0" {
		t.Errorf("unexpected default base path %q", path)
	}
}

func TestMultipartRequestHasCompleteBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if int64(len(body)) != r.ContentLength {
			t.Errorf("content length %d, body length %d", r.ContentLength, len(body))
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data; boundary=") {
			t.Errorf("unexpected content type %q", r.Header.Get("Content-Type"))
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write([]byte(`{"uploaded":["a.txt"],"errors":[]}`))
	})

	result, _, err := client.FileApi.UploadFile(context.Background(), "folder/a.txt", tempInputFile(t, "a.txt", "text"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Uploaded) != 1 || result.Uploaded[0] != "a.txt" {
		t.Errorf("unexpected result %+v", result)
	}
}

func TestPathParametersAreEscaped(t *testing.T) {
	var path string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.EscapedPath()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"exists":true,"isFolder":false}`))
	})

	result, _, err := client.StorageApi.ObjectExists(context.Background(), "Folder 1/file #1?.docx", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Exists {
		t.Error("unexpected result")
	}
	if path != "/v1.0/assembly/storage/exist/Folder%201/file%20%231%3F.docx" {
		t.Errorf("unexpected path %q", path)
	}
}

func TestFileResultDoesNotDependOnContentType(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		w.Write([]byte("%PDF"))
	})

	result, _, err := client.FileApi.DownloadFile(context.Background(), "file.pdf", nil)
	if err != nil {
		t.Fatal(err)
	}
	if content := readResult(t, result); content != "%PDF" {
		t.Errorf("unexpected result %q", content)
	}
}

func TestErrorContainsServiceErrorDescription(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"requestId":"1","error":{"code":"errorFileNotFound","message":"File not found","description":"Operation Failed."}}`))
	})

	_, resp, err := client.InfoApi.GetSupportedFileFormats(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("unexpected status %d", resp.StatusCode)
	}
	if err.Error() != "404 Not Found: File not found" {
		t.Errorf("unexpected error %q", err.Error())
	}
	var swaggerErr GenericSwaggerError
	if !errors.As(err, &swaggerErr) {
		t.Fatalf("unexpected error type %T", err)
	}
	model, ok := swaggerErr.Model().(ApiErrorResponse)
	if !ok || model.RequestId != "1" || model.Error_.Code != "errorFileNotFound" {
		t.Errorf("unexpected error model %+v", swaggerErr.Model())
	}
}

func TestErrorWithoutDescription(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	_, err := client.FolderApi.CreateFolder(context.Background(), "folder", nil)
	if err == nil || err.Error() != "401 Unauthorized" {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestSuccessWithoutResult(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Query().Get("recursive") != "true" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
	})

	if _, err := client.FolderApi.DeleteFolder(context.Background(), "folder", &FolderApiDeleteFolderOpts{Recursive: optional.NewBool(true)}); err != nil {
		t.Fatal(err)
	}
}

func TestRequestHeaders(t *testing.T) {
	var header http.Header
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		header = r.Header
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"formats":[]}`))
	})

	ctx := context.WithValue(context.Background(), ContextAccessToken, "token")
	_, _, err := client.InfoApi.GetSupportedFileFormats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if header.Get("Authorization") != "Bearer token" {
		t.Errorf("unexpected Authorization header %q", header.Get("Authorization"))
	}
	if header.Get("x-groupdocs-client") != "go sdk" || header.Get("x-groupdocs-client-version") != Version {
		t.Errorf("unexpected client headers %v", header)
	}
	if header.Get("User-Agent") != "go sdk "+Version {
		t.Errorf("unexpected User-Agent %q", header.Get("User-Agent"))
	}
}
