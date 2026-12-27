package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"share"
	"share/plugin"
	"strings"
)

var Plugin = plugin.NewNullInitDataPlugin("essence_report_integration", NewPlugin)

type poster interface {
	Do(method, url string, body []byte) (int, []byte, error)
}

type DataPlugin struct {
	plugin.DataPlugin
	receiver string
	prefix   string
	callback string
	export   string
	maxRows  int
	http     poster
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param), http: httpPoster{}, maxRows: 50000}
	if param != nil {
		if s, ok := param.GetString("urlReceiver"); ok {
			pl.receiver = strings.TrimRight(s, "/")
		}
		if s, ok := param.GetString("prefixPath"); ok {
			pl.prefix = s
		}
		if s, ok := param.GetString("callBackUrl"); ok {
			pl.callback = s
		}
		if s, ok := param.GetString("exportUrl"); ok {
			pl.export = s
		}
		if n, ok := param.GetInt("maxExcelRows"); ok && n > 0 {
			pl.maxRows = n
		}
	}
	client := &http.Client{}
	if err := share.ApplyHTTPSAgentParam(client, param); err != nil {
		return nil, err
	}
	pl.http = httpPoster{client: client}
	return pl, nil
}

func (d *DataPlugin) BeforeQueryExecutePerform(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "BeforeQueryExecutePerform")
	raw := jsonText(ctx)
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	if _, ok := (*ctx.Query.GetInput())["exportexcel"]; ok {
		return d.exportExcel(ctx)
	}
	doc := parseJSON(raw)
	if ctx.Action == plugin.DownloadAction {
		return d.getFile(ctx, doc)
	}
	if ctx.Action != plugin.SingleAction {
		return nil, nil
	}
	action, _ := nested(doc, "service", "cv_action")
	data, _ := doc["data"].(map[string]any)
	switch strings.ToLower(action) {
	case "i":
		if strings.TrimSpace(str(data["ck_d_format"])) == "" {
			return share.NewSingleResultWithData(map[string]any{
				"ck_id":    nil,
				"cv_error": map[string]any{"900": []any{}},
			}), nil
		}
		if empty(data["ck_report"]) || empty(data["cl_online"]) {
			return nil, share.NewProcessError(101, "Not found required parameters ck_report,cl_online")
		}
		session := ctx.SessionId.String()
		if ctx.Session != nil {
			doc["session"] = ctx.Session.Data
		}
		payload, _ := json.Marshal(map[string]any{
			"cct_parameter": map[string]any{
				"callback_gate_url": d.callback,
				"json":              mustJSON(doc),
				"page_object":       (*ctx.Query.GetInput())["page_object"],
				"session":           session,
			},
			"ck_format": data["ck_d_format"],
			"ck_report": data["ck_report"],
			"cl_online": data["cl_online"],
			"cv_name":   data["cv_filename"],
			"session":   session,
		})
		ans, err := d.call("POST", d.receiver+"/execute", payload)
		if err != nil {
			return nil, err
		}
		if ans["success"] != true {
			return nil, share.NewProcessError(-1, str(ans["cv_message"]))
		}
		id := str(ans["ck_id"])
		row := map[string]any{"ck_id": id, "cv_error": nil, "cv_url": d.prefix + "/" + id + "/" + session}
		if !empty(data["cl_online"]) && str(ans["cv_status"]) != "success" {
			row["cv_error"] = map[string]any{"50": []any{str(data["cv_filename"])}}
		}
		return share.NewSingleResultWithData(row), nil
	case "d":
		q := url.Values{}
		q.Set("session", ctx.SessionId.String())
		q.Set("ck_queue", str(data["ck_id"]))
		ans, err := d.call("DELETE", d.receiver+"/execute?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		if ans["success"] != true {
			return nil, share.NewProcessError(-1, str(ans["cv_message"]))
		}
		return share.NewSingleResultWithData(map[string]any{"ck_id": data["ck_id"], "cv_error": nil}), nil
	default:
		return nil, nil
	}
}

func (d *DataPlugin) exportExcel(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	bc := parseJSON(str((*ctx.Query.GetInput())["jsonbc"]))
	session := ctx.SessionId.String()
	req := map[string]any{
		"body": "json=" + jsonText(ctx), "limit": d.maxRows, "method": "POST", "stream": false, "url": d.callback,
	}
	payload, _ := json.Marshal(map[string]any{
		"cct_parameter": map[string]any{
			"export_excel": true,
			"json":         mustJSON(req),
			"jsonBC":       (*ctx.Query.GetInput())["jsonbc"],
		},
		"cl_online": true,
		"ck_format": "xlsx",
		"ck_report": d.export,
		"cv_name":   bc["excelname"],
		"session":   session,
	})
	ans, err := d.call("POST", d.receiver+"/execute", payload)
	if err != nil {
		return nil, err
	}
	if ans["success"] != true {
		return nil, share.NewProcessError(-1, str(ans["cv_message"]))
	}
	id := str(ans["ck_id"])
	row := map[string]any{
		"ck_id": id, "cv_url_response": d.prefix + "/" + id + "/" + session, "cv_error": nil,
	}
	if str(ans["cv_status"]) != "success" {
		row["cv_error"] = map[string]any{"50": []any{str(bc["excelname"])}}
	}
	return share.NewSingleResultWithData(row), nil
}

func (d *DataPlugin) getFile(ctx *plugin.Context, doc map[string]any) (*share.Result, share.ProcessError) {
	data, _ := doc["data"].(map[string]any)
	filter, _ := doc["filter"].(map[string]any)
	id := firstStr(data["ck_queue"], data["ck_id"], filter["ck_queue"], filter["ck_id"])
	q := url.Values{}
	q.Set("session", ctx.SessionId.String())
	q.Set("ck_queue", id)
	code, body, err := d.http.Do("GET", d.receiver+"/store?"+q.Encode(), nil)
	if err != nil || code >= 400 {
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		return nil, share.NewProcessError(500, msg)
	}
	return share.NewSingleResultWithData(map[string]any{"filedata": body, "ck_id": id}), nil
}

func (d *DataPlugin) call(method, url string, body []byte) (map[string]any, share.ProcessError) {
	_, resp, err := d.http.Do(method, url, body)
	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	var ans map[string]any
	if json.Unmarshal(resp, &ans) != nil {
		return nil, share.NewProcessError(500, "bad response")
	}
	return ans, nil
}

func firstStr(vals ...any) string {
	for _, v := range vals {
		if s := str(v); s != "" {
			return s
		}
	}
	return ""
}

func empty(v any) bool {
	if v == nil {
		return true
	}
	s, ok := v.(string)
	return ok && strings.TrimSpace(s) == ""
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func jsonText(ctx *plugin.Context) string {
	if s, ok := (*ctx.Query.GetInput())["json"].(string); ok {
		return s
	}
	s, _ := ctx.Params["json"].(string)
	return s
}

func parseJSON(raw string) map[string]any {
	var doc map[string]any
	_ = json.Unmarshal([]byte(raw), &doc)
	if doc == nil {
		doc = map[string]any{}
	}
	return doc
}

func nested(doc map[string]any, a, b string) (string, bool) {
	m, ok := doc[a].(map[string]any)
	if !ok {
		return "", false
	}
	s, ok := m[b].(string)
	return s, ok
}

type httpPoster struct {
	client *http.Client
}

func (p httpPoster) Do(method, rawURL string, body []byte) (int, []byte, error) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, rawURL, r)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := p.client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	return res.StatusCode, b, err
}
