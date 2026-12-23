/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"bytes"
	"net/http"
	"os"
	"testing"
)

func TestDownloadFile(t *testing.T) {
	client, ctx := setup(t)

	file, _, err := client.FileApi.DownloadFile(ctx, TableTemplate.RemotePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	local, err := os.Stat(TableTemplate.LocalPath())
	if err != nil {
		t.Fatal(err)
	}
	if size := fileSize(t, file); size != local.Size() {
		t.Errorf("downloaded %d bytes, expected %d", size, local.Size())
	}
}

func TestDownloadMissingFile(t *testing.T) {
	client, ctx := setup(t)

	_, resp, err := client.FileApi.DownloadFile(ctx, NotExist.RemotePath(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404, got %v", resp)
	}
}

func TestUploadCopyMoveDeleteFile(t *testing.T) {
	client, ctx := setup(t)
	folder := tempFolder(t, client, ctx)

	// path with characters that must be escaped in the URL
	path := folder + "/sub folder/name with spaces #1 & 100% \u0141ukasz.odt"
	uploaded, _, err := client.FileApi.UploadFile(ctx, path, TableTemplate.Open(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(uploaded.Uploaded) != 1 || len(uploaded.Errors) != 0 {
		t.Fatalf("unexpected upload result %+v", uploaded)
	}
	assertExists(t, client, ctx, path, true)

	// the content survives the upload and the download
	downloaded, _, err := client.FileApi.DownloadFile(ctx, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile(TableTemplate.LocalPath())
	if err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(downloaded.Name())
	downloaded.Close()
	os.Remove(downloaded.Name())
	if err != nil || !bytes.Equal(expected, actual) {
		t.Errorf("downloaded content differs from the uploaded one (%v)", err)
	}

	copyPath := folder + "/copy.odt"
	if _, err = client.FileApi.CopyFile(ctx, path, copyPath, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, copyPath, true)

	movePath := folder + "/moved.odt"
	if _, err = client.FileApi.MoveFile(ctx, copyPath, movePath, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, copyPath, false)
	assertExists(t, client, ctx, movePath, true)

	if _, err = client.FileApi.DeleteFile(ctx, movePath, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, movePath, false)
}
