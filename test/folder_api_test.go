/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"context"
	"strings"
	"testing"

	"github.com/antihax/optional"
	assembly "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go"
)

func TestGetFilesList(t *testing.T) {
	client, ctx := setup(t)

	list, _, err := client.FolderApi.GetFilesList(ctx, strings.TrimSuffix(TableTemplate.Folder, "/"), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range list.Value {
		if f.Name == TableTemplate.FileName {
			found = !f.IsFolder && f.Size > 0 && !f.ModifiedDate.IsZero()
		}
	}
	if !found {
		t.Errorf("%s is not listed: %+v", TableTemplate.FileName, list.Value)
	}
}

func TestCreateCopyMoveDeleteFolder(t *testing.T) {
	client, ctx := setup(t)
	folder := tempFolder(t, client, ctx)

	src := folder + "/src"
	if _, err := client.FolderApi.CreateFolder(ctx, src, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, src, true)

	copied := folder + "/copied"
	if _, err := client.FolderApi.CopyFolder(ctx, src, copied, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, copied, true)

	moved := folder + "/moved"
	if _, err := client.FolderApi.MoveFolder(ctx, copied, moved, nil); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, copied, false)
	assertExists(t, client, ctx, moved, true)

	if _, err := client.FolderApi.DeleteFolder(ctx, moved, &assembly.FolderApiDeleteFolderOpts{Recursive: optional.NewBool(true)}); err != nil {
		t.Fatal(err)
	}
	assertExists(t, client, ctx, moved, false)
}

func assertExists(t *testing.T, client *assembly.APIClient, ctx context.Context, path string, exists bool) {
	t.Helper()
	result, _, err := client.StorageApi.ObjectExists(ctx, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Exists != exists {
		t.Errorf("%s exists: %v, expected %v", path, result.Exists, exists)
	}
}
