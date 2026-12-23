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

func TestGetSupportedFileFormats(t *testing.T) {
	client, ctx := setup(t)

	result, _, err := client.InfoApi.GetSupportedFileFormats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range result.Formats {
		if f.Extension == ".docx" {
			found = f.FileFormat == "Microsoft Word"
		}
	}
	if !found {
		t.Errorf(".docx is not listed as Microsoft Word: %+v", result.Formats)
	}
}
