/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/antihax/optional"
	assembly "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go"
	. "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go/models"
)

const (
	moneyTemplate = `<<[client]>> total: <<[total]:"C">>`
	moneyData     = "{\"client\":\"J\u00fcrgen \u0141ukasz\",\"total\":1234.5}"
)

var cultures = map[string]string{
	"en-US": "J\u00fcrgen \u0141ukasz total: $1,234.50",
	"en-GB": "J\u00fcrgen \u0141ukasz total: \u00a31,234.50",
}

func tableOptions(t *testing.T, saveFormat string) AssembleOptions {
	t.Helper()
	data, err := os.ReadFile(TableData.LocalPath())
	if err != nil {
		t.Fatal(err)
	}
	return AssembleOptions{
		TemplateFileInfo: &TemplateFileInfo{FilePath: TableTemplate.RemotePath()},
		SaveFormat:       saveFormat,
		ReportData:       string(data),
	}
}

// tempTemplate creates a local template file with the given name and content.
func tempTemplate(t *testing.T, name, content string) *os.File {
	t.Helper()
	path := t.TempDir() + "/" + name
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// fileText returns the content of a file result and removes the temporary file.
func fileText(t *testing.T, file *os.File) string {
	t.Helper()
	if file == nil {
		t.Fatal("file result is nil")
	}
	defer os.Remove(file.Name())
	defer file.Close()
	b, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAssembleDocument(t *testing.T) {
	client, ctx := setup(t)

	result, _, err := client.AssembleApi.AssembleDocument(ctx, tableOptions(t, "pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if header := fileHeader(t, result, 4); header != "%PDF" {
		t.Errorf("unexpected document header %q", header)
	}
	fileSize(t, result)
}

func TestAssembleDocumentToStorage(t *testing.T) {
	client, ctx := setup(t)
	folder := tempFolder(t, client, ctx)

	options := tableOptions(t, "pdf")
	options.OutputPath = folder + "/report.pdf"
	result, _, err := client.AssembleApi.AssembleDocument(ctx, options)
	if err != nil {
		t.Fatal(err)
	}
	var saved struct {
		Path string `json:"path"`
	}
	if err = json.Unmarshal([]byte(fileText(t, result)), &saved); err != nil || saved.Path != options.OutputPath {
		t.Errorf("unexpected result %+v (%v)", saved, err)
	}
	assertExists(t, client, ctx, options.OutputPath, true)
}

func TestAssembleDocumentWithCulture(t *testing.T) {
	client, ctx := setup(t)
	folder := tempFolder(t, client, ctx)

	path := folder + "/money.txt"
	if _, _, err := client.FileApi.UploadFile(ctx, path, tempTemplate(t, "money.txt", moneyTemplate), nil); err != nil {
		t.Fatal(err)
	}
	for culture, expected := range cultures {
		options := AssembleOptions{
			TemplateFileInfo: &TemplateFileInfo{FilePath: path},
			SaveFormat:       "txt",
			ReportData:       moneyData,
			Culture:          culture,
		}
		result, _, err := client.AssembleApi.AssembleDocument(ctx, options)
		if err != nil {
			t.Fatal(err)
		}
		if text := fileText(t, result); !strings.Contains(text, expected) {
			t.Errorf("%s: %q does not contain %q", culture, text, expected)
		}
	}
}

func TestAssembleDocumentWithoutReportData(t *testing.T) {
	client, ctx := setup(t)

	options := tableOptions(t, "pdf")
	options.ReportData = ""
	_, resp, err := client.AssembleApi.AssembleDocument(ctx, options)
	if err == nil {
		t.Fatal("expected an error")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unexpected status %d", resp.StatusCode)
	}
	if message := apiError(t, err).Message; !strings.Contains(message, "ReportData") {
		t.Errorf("unexpected message %q", message)
	}
}

func TestAssembleDocumentDirect(t *testing.T) {
	client, ctx := setup(t)

	data, err := os.ReadFile(TableData.LocalPath())
	if err != nil {
		t.Fatal(err)
	}
	result, _, err := client.AssembleApi.AssembleDocumentDirect(ctx, "pdf", TableTemplate.Open(t), string(data), nil)
	if err != nil {
		t.Fatal(err)
	}
	if header := fileHeader(t, result, 4); header != "%PDF" {
		t.Errorf("unexpected document header %q", header)
	}
	fileSize(t, result)
}

func TestAssembleDocumentDirectWithCulture(t *testing.T) {
	client, ctx := setup(t)

	for culture, expected := range cultures {
		result, _, err := client.AssembleApi.AssembleDocumentDirect(ctx, "txt", tempTemplate(t, "money.txt", moneyTemplate), moneyData,
			&assembly.AssembleApiAssembleDocumentDirectOpts{Culture: optional.NewString(culture)})
		if err != nil {
			t.Fatal(err)
		}
		if text := fileText(t, result); !strings.Contains(text, expected) {
			t.Errorf("%s: %q does not contain %q", culture, text, expected)
		}
	}
}

func TestAssembleDocumentDirectUnsupportedFormat(t *testing.T) {
	client, ctx := setup(t)

	_, resp, err := client.AssembleApi.AssembleDocumentDirect(ctx, "zzz", tempTemplate(t, "money.txt", moneyTemplate), moneyData, nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unexpected status %d", resp.StatusCode)
	}
	if message := apiError(t, err).Message; message != "Format 'zzz' is not supported." {
		t.Errorf("unexpected message %q", message)
	}
}
