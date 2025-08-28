package util

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func XMLToJSON(xmlData []byte) ([]byte, error) {
	if len(xmlData) == 0 {
		return nil, nil
	}

	dec := xml.NewDecoder(bytes.NewReader(xmlData))
	stack := []map[string]interface{}{} // stack of nodes
	var root map[string]interface{}     // will hold the contents of the outermost element
	var xmlRootKey string

	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return nil, fmt.Errorf("xml decode error: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			if xmlRootKey == "" {
				xmlRootKey = t.Name.Local
			}

			node := map[string]interface{}{}
			// push
			stack = append(stack, node)

			if len(stack) > 1 {
				parent := stack[len(stack)-2]
				// attach node to parent under this element name (handle repeats)
				if existing, ok := parent[t.Name.Local]; ok {
					switch ex := existing.(type) {
					case []interface{}:
						parent[t.Name.Local] = append(ex, node)
					default:
						parent[t.Name.Local] = []interface{}{ex, node}
					}
				} else {
					parent[t.Name.Local] = node
				}
			} else {
				// top-level element content (we intentionally do not keep the
				// top-level element name, we keep its children as root)
				root = node
			}

		case xml.EndElement:
			// pop
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}

		case xml.CharData:
			if len(stack) == 0 {
				continue
			}
			text := string(bytes.TrimSpace([]byte(t)))
			if text == "" {
				continue
			}
			current := stack[len(stack)-1]
			// set text; if element also has child elements, keep them plus "#text"
			if prev, ok := current["#text"]; ok {
				// concatenate if multiple CharData blocks appear
				current["#text"] = fmt.Sprintf("%s%s", prev, text)
			} else {
				current["#text"] = text
			}
		}
	}

	if root == nil {
		// empty document -> return empty object
		return json.MarshalIndent(map[string]interface{}{}, "", "  ")
	}

	simplified := normalizeJSON(root)
	simplified = map[string]interface{}{
		xmlRootKey: simplified,
	}

	// marshal result as pretty JSON bytes
	return json.MarshalIndent(simplified, "", "  ")
}

// normalizeJSON normalizes structure:
// - converts maps that are just {"#text": "foo"} -> "foo".
// - converts maps that are just {"childname": [ ... ]} -> the array (so parentKey: array).
// - converts strings to float, int or bool if possible.
// - converts empty values to null.
func normalizeJSON(v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		// empty element -> null
		if len(val) == 0 {
			return nil
		}

		// If map has exactly one key "#text", return the text value.
		if len(val) == 1 {
			if txt, ok := val["#text"]; ok {
				return convertString(txt.(string))
			}

			// If map has exactly one key whose value is an array, return that array.
			for _, sub := range val {
				if arr, ok := sub.([]interface{}); ok {
					// simplify elements of the array
					for i := range arr {
						arr[i] = normalizeJSON(arr[i])
					}
					return arr
				}
			}
		}

		// otherwise recursively simplify children
		for k, sub := range val {
			val[k] = normalizeJSON(sub)
		}

		return val

	case []interface{}:
		for i := range val {
			val[i] = normalizeJSON(val[i])
		}
		return val

	default:
		return val
	}
}

// convertString tries to convert string to int or float or bool, fallback to string.
func convertString(s string) interface{} {
	// Trim spaces just in case
	s = strings.TrimSpace(s)

	// If starts with "+" or (more than 1 digit and starts with "0"), keep as string.
	if strings.HasPrefix(s, "+") || (len(s) > 1 && strings.HasPrefix(s, "0")) {
		return s
	}

	// Try int
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}

	// Try float
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}

	// Try bool
	if b, err := strconv.ParseBool(s); err == nil {
		return b
	}

	// Fallback string
	return s
}
