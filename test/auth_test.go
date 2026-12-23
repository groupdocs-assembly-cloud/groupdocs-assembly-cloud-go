/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package test

import (
	"strings"
	"testing"
)

func TestAuthErrorWhenAppSidNotFound(t *testing.T) {
	setup(t)
	client, ctx := newClient("test", "test")

	_, _, err := client.InfoApi.GetSupportedFileFormats(ctx)
	if err == nil || !strings.Contains(err.Error(), "invalid_client") {
		t.Fatalf("expected invalid_client error, got %v", err)
	}
}

func TestAuthErrorWhenAppKeyNotFound(t *testing.T) {
	setup(t)
	client, ctx := newClient(testSettings.AppSid, "test")

	_, _, err := client.InfoApi.GetSupportedFileFormats(ctx)
	if err == nil || !strings.Contains(err.Error(), "invalid_client") {
		t.Fatalf("expected invalid_client error, got %v", err)
	}
}
