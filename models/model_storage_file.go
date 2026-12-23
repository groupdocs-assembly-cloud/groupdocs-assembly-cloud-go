/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

import (
	"encoding/json"
	"time"
)

// File or folder information
type StorageFile struct {
	// File or folder name.
	Name string `json:"Name,omitempty"`
	// True if it is a folder.
	IsFolder bool `json:"IsFolder"`
	// File or folder last modified DateTime.
	ModifiedDate time.Time `json:"ModifiedDate,omitempty"`
	// File or folder size.
	Size int64 `json:"Size"`
	// File or folder path.
	Path string `json:"Path,omitempty"`
}

// UnmarshalJSON decodes StorageFile, accepting dates with or without a time zone.
func (m *StorageFile) UnmarshalJSON(data []byte) error {
	type alias StorageFile
	aux := struct {
		*alias
		ModifiedDate *jsonTime `json:"ModifiedDate"`
	}{alias: (*alias)(m)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.ModifiedDate != nil {
		m.ModifiedDate = time.Time(*aux.ModifiedDate)
	}
	return nil
}
