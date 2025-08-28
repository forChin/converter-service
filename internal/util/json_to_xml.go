package util

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strconv"
)

// JSONToXML converts JSON bytes to XML bytes using the given root element name.
func JSONToXML(jsonBytes []byte) ([]byte, error) {
	if len(jsonBytes) == 0 {
		return nil, nil
	}

	var v interface{}
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.UseNumber() // preserve numbers as json.Number to avoid float rounding
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("invalid json: %w", err)
	}

	buf := &bytes.Buffer{}
	// write XML header
	// buf.WriteString(xml.Header)
	enc := xml.NewEncoder(buf)
	enc.Indent("", "  ")

	if err := encodeXMLElement(enc, "root", v); err != nil {
		return nil, err
	}
	if err := enc.Flush(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeXMLElement writes an element named `name` representing value v to enc.
func encodeXMLElement(enc *xml.Encoder, name string, v interface{}) error {
	start := xml.StartElement{Name: xml.Name{Local: name}}
	if err := enc.EncodeToken(start); err != nil {
		return err
	}

	switch vv := v.(type) {
	case map[string]interface{}:
		// object -> each key becomes a nested element
		for k, val := range vv {
			if err := encodeXMLElement(enc, k, val); err != nil {
				return err
			}
		}

	case []interface{}:
		// arrays -> repeat same element name for items (use "item")
		for _, item := range vv {
			// You can change "item" to something else or derive from context if needed
			if err := encodeXMLElement(enc, "item", item); err != nil {
				return err
			}
		}

	case json.Number:
		// preserve json number representation
		if err := enc.EncodeToken(xml.CharData([]byte(vv.String()))); err != nil {
			return err
		}

	case string:
		if err := enc.EncodeToken(xml.CharData([]byte(vv))); err != nil {
			return err
		}

	case float64:
		// fallback numeric type
		s := strconv.FormatFloat(vv, 'f', -1, 64)
		if err := enc.EncodeToken(xml.CharData([]byte(s))); err != nil {
			return err
		}

	case bool:
		if err := enc.EncodeToken(xml.CharData([]byte(strconv.FormatBool(vv)))); err != nil {
			return err
		}

	case nil:
		// empty element (no content)

	default:
		// try to marshal unknown types to JSON and embed as text
		b, err := json.Marshal(vv)
		if err != nil {
			return err
		}
		if err := enc.EncodeToken(xml.CharData(b)); err != nil {
			return err
		}
	}

	// write end element
	if err := enc.EncodeToken(start.End()); err != nil {
		return err
	}

	return nil
}
