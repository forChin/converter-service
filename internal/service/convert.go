package service

import (
	"github.com/project/converter-service/internal/models"
	"github.com/project/converter-service/internal/util"
)

// Convert converts json to xml and vice versa.
func Convert(body []byte, contentType string) ([]byte, string, error) {
	if contentType == models.ContentTypeJSON {
		b, err := util.JSONToXML(body)
		return b, models.ContentTypeXML, err
	}

	if contentType == models.ContentTypeXML {
		b, err := util.XMLToJSON(body)
		return b, models.ContentTypeJSON, err
	}

	return nil, "", nil
}
