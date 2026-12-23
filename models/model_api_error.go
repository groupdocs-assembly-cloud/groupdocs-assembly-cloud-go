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

type ApiError struct {
	Code        string    `json:"Code,omitempty"`
	Message     string    `json:"Message,omitempty"`
	Description string    `json:"Description,omitempty"`
	DateTime    time.Time `json:"DateTime,omitempty"`
	InnerError  *ApiError `json:"InnerError,omitempty"`
}

// UnmarshalJSON decodes ApiError, accepting dates with or without a time zone.
func (m *ApiError) UnmarshalJSON(data []byte) error {
	type alias ApiError
	aux := struct {
		*alias
		DateTime *jsonTime `json:"DateTime"`
	}{alias: (*alias)(m)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.DateTime != nil {
		m.DateTime = time.Time(*aux.DateTime)
	}
	return nil
}
