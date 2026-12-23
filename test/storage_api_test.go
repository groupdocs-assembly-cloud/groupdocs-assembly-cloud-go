/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"testing"
)

func TestGetDiscUsage(t *testing.T) {
	client, ctx := setup(t)

	usage, _, err := client.StorageApi.GetDiscUsage(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if usage.TotalSize <= usage.UsedSize || usage.UsedSize <= 0 {
		t.Errorf("unexpected disc usage %+v", usage)
	}
}

func TestStorageExists(t *testing.T) {
	client, ctx := setup(t)

	result, _, err := client.StorageApi.StorageExists(ctx, "no-such-storage")
	if err != nil {
		t.Fatal(err)
	}
	if result.Exists {
		t.Error("storage must not exist")
	}
}

func TestGetFileVersions(t *testing.T) {
	client, ctx := setup(t)

	versions, _, err := client.StorageApi.GetFileVersions(ctx, TableTemplate.RemotePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var latest []string
	for _, v := range versions.Value {
		if v.IsLatest {
			latest = append(latest, v.Name)
		}
	}
	if len(latest) != 1 || latest[0] != TableTemplate.FileName {
		t.Errorf("unexpected versions %+v", versions)
	}
}

func TestObjectExists(t *testing.T) {
	client, ctx := setup(t)

	result, _, err := client.StorageApi.ObjectExists(ctx, TableTemplate.RemotePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Exists || result.IsFolder {
		t.Errorf("unexpected result %+v", result)
	}

	result, _, err = client.StorageApi.ObjectExists(ctx, NotExist.RemotePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Exists {
		t.Errorf("unexpected result %+v", result)
	}
}
