package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func soapCall(client *http.Client, wsdl, query string, params map[string]any) ([]map[string]any, error) {
	if wsdl == "" {
		return nil, fmt.Errorf("urlWSDL is empty")
	}
	body := bytes.NewBufferString(`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><ws:getDataEx xmlns:ws="http://ws.crm.tii.ru"><queryID>`)
	_ = xml.EscapeText(body, []byte(query))
	body.WriteString(`</queryID><params>`)
	for k, v := range params {
		body.WriteString(`<item><key>`)
		_ = xml.EscapeText(body, []byte(k))
		body.WriteString(`</key><value>`)
		_ = xml.EscapeText(body, []byte(fmt.Sprint(v)))
		body.WriteString(`</value></item>`)
	}
	body.WriteString(`</params></ws:getDataEx></soap:Body></soap:Envelope>`)
	req, err := http.NewRequest(http.MethodPost, wsdl, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/xml")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return soapRows(raw)
}

func soapRows(raw []byte) ([]map[string]any, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var rows []map[string]any
	row := map[string]any{}
	var key string
	var capture string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			capture = strings.ToLower(t.Name.Local)
		case xml.EndElement:
			if strings.EqualFold(t.Name.Local, "item") && len(row) > 0 && key == "" {
				rows = append(rows, row)
				row = map[string]any{}
			}
			capture = ""
		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if text == "" {
				continue
			}
			if capture == "key" {
				key = strings.ToLower(text)
			} else if capture == "value" && key != "" {
				if _, exists := row[key]; exists {
					rows = append(rows, row)
					row = map[string]any{}
				}
				row[key] = text
				key = ""
			}
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	return rows, nil
}
