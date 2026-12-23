/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

// Package test contains integration tests that call GroupDocs.Assembly Cloud API.
//
// Credentials and API URL are read from TEST_APP_SID, TEST_APP_KEY and TEST_API_BASE_URL environment variables.
// The tests are skipped when the credentials are not set. Get your Client Id and Client Secret at
// https://dashboard.groupdocs.cloud (free registration is required).
package test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/antihax/optional"
	assembly "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go"
	. "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go/models"
	"golang.org/x/oauth2/clientcredentials"
)

// TestFile describes a test file: it is stored locally in testdata/<FileName> and in the cloud storage at <Folder><FileName>.
type TestFile struct {
	FileName string
	Folder   string
}

var (
	TableTemplate = TestFile{FileName: "TableFeatures.odt", Folder: "assembly-sdk-tests/"}
	TableData     = TestFile{FileName: "TableData.json", Folder: "assembly-sdk-tests/"}
	NotExist      = TestFile{FileName: "not-exist.odt", Folder: "assembly-sdk-tests/"}

	TestFiles = []TestFile{TableTemplate, TableData}
)

// RemotePath returns the path of the file in the cloud storage.
func (f TestFile) RemotePath() string {
	return f.Folder + f.FileName
}

// LocalPath returns the absolute path of the local copy of the file.
func (f TestFile) LocalPath() string {
	path, err := filepath.Abs(filepath.Join("testdata", f.FileName))
	if err != nil {
		panic(err)
	}
	return path
}

// Open opens the local copy of the file.
func (f TestFile) Open(t *testing.T) *os.File {
	t.Helper()
	file, err := os.Open(f.LocalPath())
	if err != nil {
		t.Fatalf("open %s: %v", f.LocalPath(), err)
	}
	return file
}

type settings struct {
	AppSid     string
	AppKey     string
	ApiBaseUrl string
}

func setting(name, defaultValue string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return defaultValue
}

var testSettings = settings{
	AppSid:     setting("TEST_APP_SID", ""),
	AppKey:     setting("TEST_APP_KEY", ""),
	ApiBaseUrl: strings.TrimRight(setting("TEST_API_BASE_URL", "https://api.groupdocs.cloud"), "/"),
}

var (
	uploadOnce sync.Once
	uploadErr  error
)

// newClient creates an API client and a context authenticated with the given credentials.
func newClient(appSid, appKey string) (*assembly.APIClient, context.Context) {
	cfg := assembly.NewConfiguration()
	cfg.BasePath = testSettings.ApiBaseUrl + "/v1.0"

	conf := clientcredentials.Config{
		ClientID:     appSid,
		ClientSecret: appKey,
		TokenURL:     testSettings.ApiBaseUrl + "/connect/token",
	}
	ctx := context.WithValue(context.Background(), assembly.ContextOAuth2, conf.TokenSource(context.Background()))

	return assembly.NewAPIClient(cfg), ctx
}

// setup returns an API client for the test credentials and makes sure the test files are in the storage.
// The test is skipped when credentials are not configured.
func setup(t *testing.T) (*assembly.APIClient, context.Context) {
	t.Helper()
	if testSettings.AppSid == "" || testSettings.AppKey == "" {
		t.Skip("TEST_APP_SID and TEST_APP_KEY are not set")
	}

	client, ctx := newClient(testSettings.AppSid, testSettings.AppKey)

	uploadOnce.Do(func() {
		for _, f := range TestFiles {
			exist, _, err := client.StorageApi.ObjectExists(ctx, f.RemotePath(), nil)
			if err != nil {
				uploadErr = err
				return
			}
			if exist.Exists {
				continue
			}
			file, err := os.Open(f.LocalPath())
			if err != nil {
				uploadErr = err
				return
			}
			if _, _, err = client.FileApi.UploadFile(ctx, f.RemotePath(), file, nil); err != nil {
				uploadErr = err
				return
			}
		}
	})
	if uploadErr != nil {
		t.Fatalf("upload test files: %v", uploadErr)
	}

	return client, ctx
}

// tempFolder creates a unique folder name in the storage, removed when the test completes.
// Unique names let tests of several SDKs run at the same time with the same account.
func tempFolder(t *testing.T, client *assembly.APIClient, ctx context.Context) string {
	t.Helper()
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	folder := "go-test-" + hex.EncodeToString(b)
	t.Cleanup(func() {
		client.FolderApi.DeleteFolder(ctx, folder, &assembly.FolderApiDeleteFolderOpts{Recursive: optional.NewBool(true)})
	})
	return folder
}

// apiError returns the error description returned by the service.
func apiError(t *testing.T, err error) *ApiError {
	t.Helper()
	var swaggerErr assembly.GenericSwaggerError
	if !errors.As(err, &swaggerErr) {
		t.Fatalf("expected GenericSwaggerError, got %T: %v", err, err)
	}
	model, ok := swaggerErr.Model().(ApiErrorResponse)
	if !ok || model.Error_ == nil {
		t.Fatalf("expected ApiErrorResponse model, got %T (%s)", swaggerErr.Model(), swaggerErr.Body())
	}
	return model.Error_
}

// fileSize returns the size of a file result and removes the temporary file.
func fileSize(t *testing.T, file *os.File) int64 {
	t.Helper()
	if file == nil {
		t.Fatal("file result is nil")
	}
	defer os.Remove(file.Name())
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

// fileHeader returns the first bytes of a file result.
func fileHeader(t *testing.T, file *os.File, n int) string {
	t.Helper()
	b := make([]byte, n)
	if _, err := file.ReadAt(b, 0); err != nil {
		t.Fatal(err)
	}
	return string(b)
}
