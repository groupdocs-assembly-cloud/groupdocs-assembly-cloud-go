/*
 * GroupDocs.Assembly Cloud API Reference
 *
 * Please visit [Dashboard](https://dashboard.groupdocs.cloud/#/applications) to obtain your Client Id and Client Secret keys.
 *
 */

package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// Options of load and convert options models are pointers: an option that is not set (nil) is not sent,
// so the service uses its default value. Use the helpers below to set an option, for example:
//
//	options := models.PdfConvertOptions{Dpi: models.PtrInt32(300), Linearize: models.PtrBool(false)}

// Ptr returns a pointer to a copy of v.
func Ptr[T any](v T) *T {
	return &v
}

// PtrBool returns a pointer to a bool value.
func PtrBool(v bool) *bool {
	return &v
}

// PtrInt32 returns a pointer to an int32 value.
func PtrInt32(v int32) *int32 {
	return &v
}

// PtrInt64 returns a pointer to an int64 value.
func PtrInt64(v int64) *int64 {
	return &v
}

// PtrFloat64 returns a pointer to a float64 value.
func PtrFloat64(v float64) *float64 {
	return &v
}

// unmarshalEnum decodes an enum value, given either as a name or as a number (index of the value).
func unmarshalEnum(data []byte, values []string) (string, error) {
	if bytes.Equal(data, []byte("null")) {
		return "", nil
	}
	var name string
	if err := json.Unmarshal(data, &name); err == nil {
		return name, nil
	}
	var index int
	if err := json.Unmarshal(data, &index); err != nil {
		return "", fmt.Errorf("invalid enum value %s", data)
	}
	if index < 0 || index >= len(values) {
		return "", fmt.Errorf("enum value %d is out of range", index)
	}
	return values[index], nil
}

// jsonTime decodes a date returned by the service. Dates without a time zone are treated as UTC.
type jsonTime time.Time

var jsonTimeLayouts = []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02"}

func (j *jsonTime) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		return nil
	}
	for _, layout := range jsonTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			*j = jsonTime(t)
			return nil
		}
	}
	return fmt.Errorf("cannot parse date %q", s)
}
