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

// The error details
type ErrorDetails struct {
	// The request id
	RequestId string `json:"RequestId,omitempty"`
	// Date
	Date time.Time `json:"Date"`
}

// UnmarshalJSON decodes ErrorDetails, accepting dates with or without a time zone.
func (m *ErrorDetails) UnmarshalJSON(data []byte) error {
	type alias ErrorDetails
	aux := struct {
		*alias
		Date *jsonTime `json:"Date"`
	}{alias: (*alias)(m)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Date != nil {
		m.Date = time.Time(*aux.Date)
	}
	return nil
}
