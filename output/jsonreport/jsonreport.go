package jsonreport

import (
	"encoding/json"
	"io"

	"aegisdb-lib/model"
)

func Marshal(report *model.Report) ([]byte, error) {
	return json.Marshal(report)
}

func MarshalIndent(report *model.Report, prefix string, indent string) ([]byte, error) {
	return json.MarshalIndent(report, prefix, indent)
}

func Write(writer io.Writer, report *model.Report) error {
	encoder := json.NewEncoder(writer)
	return encoder.Encode(report)
}

func WriteIndent(writer io.Writer, report *model.Report, prefix string, indent string) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent(prefix, indent)
	return encoder.Encode(report)
}
