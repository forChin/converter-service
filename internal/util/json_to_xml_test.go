package util

import (
	_ "embed"
	"path/filepath"
	"testing"

	"github.com/ajankovic/xdiff"
	"github.com/ajankovic/xdiff/parser"
)

//go:embed testdata/json-to-xml/case1.json
var jxCase1JSON []byte

//go:embed testdata/json-to-xml/case1.xml
var jxCase1XML []byte

//go:embed testdata/json-to-xml/case2.json
var jxCase2JSON []byte

//go:embed testdata/json-to-xml/case2.xml
var jxCase2XML []byte

//go:embed testdata/json-to-xml/case3.json
var jxCase3JSON []byte

//go:embed testdata/json-to-xml/case3.xml
var jxCase3XML []byte

//go:embed testdata/json-to-xml/case4.json
var jxCase4JSON []byte

//go:embed testdata/json-to-xml/case4.xml
var jxCase4XML []byte

//go:embed testdata/json-to-xml/case5.json
var jxCase5JSON []byte

//go:embed testdata/json-to-xml/case5.xml
var jxCase5XML []byte

//go:embed testdata/json-to-xml/case6.json
var jxCase6JSON []byte

//go:embed testdata/json-to-xml/case6.xml
var jxCase6XML []byte

func TestJSONToXML(t *testing.T) {
	tests := []struct {
		name      string
		jsonInput []byte
		expected  []byte
	}{
		{"Case1", jxCase1JSON, jxCase1XML},
		{"Case2", jxCase2JSON, jxCase2XML},
		{"Case3", jxCase3JSON, jxCase3XML},
		{"Case4", jxCase4JSON, jxCase4XML},
		{"Case5", jxCase5JSON, jxCase5XML},
		{"Case6", jxCase6JSON, jxCase6XML},
		{"Case7", nil, nil},
		{"Case8", []byte{}, []byte{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualXML, err := JSONToXML(tt.jsonInput)
			if err != nil {
				t.Fatalf("JSONToXML error: %v", err)
			}

			p := parser.New()
			actualTree, err := p.ParseBytes(actualXML)
			if err != nil {
				t.Fatalf("parse to xml error: %v", err)
			}
			expectedTree, err := p.ParseBytes(tt.expected)
			if err != nil {
				t.Fatalf("parse to xml error: %v", err)
			}

			diff, err := xdiff.Compare(actualTree, expectedTree)
			if err != nil {
				t.Fatalf("Compare xmls error: %v", err)
			}
			if len(diff) > 0 {
				t.Errorf("mismatch for %s:\nExpected: %s\nGot: %s",
					filepath.Base(tt.name),
					string(tt.expected),
					string(actualXML),
				)
			}
		})
	}
}
