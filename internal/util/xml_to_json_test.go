package util

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"path/filepath"
	"testing"
)

//go:embed testdata/xml-to-json/case1.xml
var xjCase1XML []byte

//go:embed testdata/xml-to-json/case1.json
var xjCase1JSON []byte

//go:embed testdata/xml-to-json/case2.xml
var xjCase2XML []byte

//go:embed testdata/xml-to-json/case2.json
var xjCase2JSON []byte

//go:embed testdata/xml-to-json/case3.xml
var xjCase3XML []byte

//go:embed testdata/xml-to-json/case3.json
var xjCase3JSON []byte

//go:embed testdata/xml-to-json/case4.xml
var xjCase4XML []byte

//go:embed testdata/xml-to-json/case4.json
var xjCase4JSON []byte

//go:embed testdata/xml-to-json/case5.xml
var xjCase5XML []byte

//go:embed testdata/xml-to-json/case5.json
var xjCase5JSON []byte

//go:embed testdata/xml-to-json/case6.xml
var xjCase6XML []byte

//go:embed testdata/xml-to-json/case6.json
var xjCase6JSON []byte

func TestXMLToJSON(t *testing.T) {
	tests := []struct {
		name     string
		xmlInput []byte
		expected []byte
	}{
		{"Case1", xjCase1XML, xjCase1JSON},
		{"Case2", xjCase2XML, xjCase2JSON},
		{"Case3", xjCase3XML, xjCase3JSON},
		{"Case4", xjCase4XML, xjCase4JSON},
		{"Case5", xjCase5XML, xjCase5JSON},
		{"Case6", xjCase6XML, xjCase6JSON},
		{"Case7", nil, nil},
		{"Case8", []byte{}, []byte{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualJSON, err := XMLToJSON(tt.xmlInput)
			if err != nil {
				t.Fatalf("XMLToJSON error: %v", err)
			}

			compactActual, err := compactJSON(actualJSON)
			if err != nil {
				t.Fatalf("compact actual failed: %v", err)
			}

			compactExpected, err := compactJSON(tt.expected)
			if err != nil {
				t.Fatalf("compact expected failed: %v", err)
			}

			if !bytes.Equal(compactActual, compactExpected) {
				t.Errorf("mismatch for %s:\nExpected: %s\nGot: %s",
					filepath.Base(tt.name),
					compactExpected,
					compactActual)
			}
		})
	}
}

func compactJSON(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}

	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}
	return json.Marshal(obj) // compact version for comparison
}
