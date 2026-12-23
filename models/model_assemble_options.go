/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

// Assemble options data which is using for specifying assemble options, like template name, save format, report data and etc.
type AssembleOptions struct {
	// Gets or sets the template name which is located on storage.
	TemplateFileInfo *TemplateFileInfo `json:"TemplateFileInfo,omitempty"`
	// Gets or sets a save format for assembled document.
	SaveFormat string `json:"SaveFormat,omitempty"`
	// Gets or sets a data for report.
	ReportData string `json:"ReportData,omitempty"`
	// Gets or sets result path of a built document.
	OutputPath string `json:"OutputPath,omitempty"`
	// Gets or sets a name of the culture which is used to format numbers, dates and currency in the document, e.g. "en-US" or "de-DE". The server culture is used by default.
	Culture string `json:"Culture,omitempty"`
}
