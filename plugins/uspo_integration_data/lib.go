package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"share"
	"share/plugin"
	"strings"
	"time"
)

var Plugin = plugin.NewNullInitDataPlugin("uspo_integration", NewPlugin)

type poster interface {
	Do(method, url string, body []byte) (int, []byte, error)
}

type DataPlugin struct {
	plugin.DataPlugin
	receiver string
	prefix   string
	notify   string
	callback string
	export   string
	maxRows  int
	http     poster
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param), http: httpPoster{}, maxRows: 50000}
	if param == nil {
		return pl, nil
	}
	if s, ok := param.GetString("urlReceiver"); ok {
		pl.receiver = strings.TrimRight(s, "/")
	}
	if s, ok := param.GetString("prefixPath"); ok {
		pl.prefix = s
	}
	if s, ok := param.GetString("queryNotification"); ok {
		pl.notify = strings.ToLower(s)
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
	client := &http.Client{}
	if err := share.ApplyHTTPSAgentParam(client, param); err != nil {
		return nil, err
	}
	pl.http = httpPoster{client: client}
	return pl, nil
}

func (d *DataPlugin) BeforeInitQueryPerform(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, d.Name(), "BeforeInitQueryPerform")
	if !strings.EqualFold(ctx.QueryName, d.notify) || d.notify == "" || ctx.Action != plugin.SingleAction {
		return nil
	}
	doc := parseJSON(jsonText(ctx))
	incoming, _ := doc["incomingData"].(map[string]any)
	params, _ := incoming["params"].(map[string]any)
	inner := parseJSON(str(params["json"]))
	sess, _ := inner["session"].(map[string]any)
	if ctx.Session == nil && sess != nil {
		s := share.NewSession()
		s.Data = sess
		ctx.Session = &s
		ctx.Query.SetIsNeedSession(false)
	}
	user := ""
	if sess != nil {
		user = str(sess["idUser"])
		for k, v := range sess {
			(*ctx.Query.GetInput())["sess_"+k] = v
		}
	}
	now := time.Now()
	msg := map[string]any{}
	if params["export_excel"] != nil && params["export_excel"] != false && params["export_excel"] != "" {
		if str(doc["status"]) == "success" {
			msg["export_excel"] = d.prefix + "/" + str(doc["queueId"]) + "/" + str(sess["session"])
		} else {
			msg["cv_error"] = map[string]any{"50": []any{"Выгрузка в excel"}}
		}
	} else {
		code := "50"
		if str(doc["status"]) == "success" {
			code = "47"
		}
		msg["cv_error"] = map[string]any{code: []any{doc["reportName"]}}
		msg["reloadpageobject"] = inner["reloadpageobject"]
	}
	body, _ := json.Marshal(map[string]any{
		"data": map[string]any{
			"cd_st":      now.Format("2006-01-02T15:04:05"),
			"cd_en":      now.Add(24 * time.Hour).Format("2006-01-02T15:04:05"),
			"cl_sent":    0,
			"ck_user":    user,
			"cv_message": mustJSON(msg),
		},
		"service": map[string]any{"cv_action": "I"},
	})
	(*ctx.Query.GetInput())["json"] = string(body)
	return nil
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
	if strings.EqualFold(ctx.QueryName, d.notify) && d.notify != "" {
		return nil, nil
	}
	if ctx.Action != plugin.SingleAction {
		return nil, nil
	}
	doc := parseJSON(raw)
	action, _ := nested(doc, "service", "cv_action")
	data, _ := doc["data"].(map[string]any)
	switch strings.ToLower(action) {
	case "i":
		if strings.TrimSpace(str(data["ck_d_format"])) == "" {
			return err900(), nil
		}
		if empty(data["ck_report"]) || empty(data["cl_online"]) {
			return nil, share.NewProcessError(101, "Not found required parameters ck_report,cl_online")
		}
		session := ctx.SessionId.String()
		user := ""
		if ctx.Session != nil {
			doc["session"] = ctx.Session.Data
			if ctx.Session.Data != nil {
				user = str(ctx.Session.Data["ck_id"])
			}
		}
		params := map[string]any{
			"callback_gate_url": d.callback,
			"json":              mustJSON(doc),
			"page_object":       (*ctx.Query.GetInput())["page_object"],
			"session":           session,
		}
		if str(data["ck_d_format"]) == "csv" {
			params["REPORT_LOCALE"] = "en_EN"
		}
		payload, _ := json.Marshal(map[string]any{
			"parameters":   params,
			"cleanDate":    data["cd_cleaning"],
			"reportFormat": data["ck_d_format"],
			"reportId":     data["ck_report"],
			"reportName":   data["cv_filename"],
			"session":      session,
			"user":         user,
		})
		ans, err := d.postJSON(d.receiver+"/accept", payload)
		if err != nil {
			return nil, err
		}
		if empty(ans["resultCode"]) && empty(ans["queueId"]) {
			return nil, share.NewProcessError(-1, "Error execute printServer")
		}
		id := str(ans["queueId"])
		status := "success"
		if !empty(data["cl_online"]) {
			var stErr share.ProcessError
			status, stErr = d.poll(id, session)
			if stErr != nil {
				return nil, stErr
			}
		}
		row := map[string]any{"ck_id": id, "cv_error": nil, "cv_url": d.prefix + "/" + id + "/" + session}
		if status != "success" {
			row["cv_url"] = nil
			row["cv_error"] = map[string]any{"50": []any{str(data["cv_filename"])}}
		}
		return share.NewSingleResultWithData(row), nil
	case "d":
		id := str(data["ck_id"])
		user := ""
		if ctx.Session != nil && ctx.Session.Data != nil {
			user = str(ctx.Session.Data["ck_id"])
		}
		payload, _ := json.Marshal(map[string]any{"queueId": id, "session": ctx.SessionId.String(), "user": user})
		ans, err := d.postJSON(d.receiver+"/queue-delete", payload)
		if err != nil {
			return nil, err
		}
		if str(ans["resultCode"]) != "success" && ans["resultCode"] != true {
			return nil, share.NewProcessError(-1, "Error execute printServer")
		}
		return share.NewSingleResultWithData(map[string]any{"ck_id": id, "cv_error": nil}), nil
	default:
		return nil, nil
	}
}

func (d *DataPlugin) exportExcel(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	bc := parseJSON(str((*ctx.Query.GetInput())["jsonbc"]))
	session := ctx.SessionId.String()
	req := map[string]any{
		"body":    "json=" + jsonText(ctx),
		"limit":   d.maxRows,
		"method":  "POST",
		"stream":  false,
		"url":     d.callback,
		"session": map[string]any{"session": session},
	}
	if ctx.Session != nil && ctx.Session.Data != nil {
		sess := map[string]any{"session": session}
		for k, v := range ctx.Session.Data {
			sess[k] = v
		}
		req["session"] = sess
	}
	payload, _ := json.Marshal(map[string]any{
		"parameters": map[string]any{
			"export_excel": true,
			"json":         mustJSON(req),
			"jsonBC":       (*ctx.Query.GetInput())["jsonbc"],
		},
		"reportFormat": "xlsx",
		"reportId":     d.export,
		"reportName":   bc["excelname"],
		"session":      session,
	})
	ans, err := d.postJSON(d.receiver+"/accept", payload)
	if err != nil {
		return nil, err
	}
	id := str(ans["queueId"])
	if id == "" {
		return nil, share.NewProcessError(-1, "Error response print Server")
	}
	status, err := d.poll(id, session)
	if err != nil {
		return nil, err
	}
	row := map[string]any{"ck_id": id, "cv_url_response": d.prefix + "/" + id + "/" + session, "cv_error": nil}
	if status != "success" {
		row["cv_error"] = map[string]any{"50": []any{str(bc["excelname"])}}
	}
	return share.NewSingleResultWithData(row), nil
}

func (d *DataPlugin) poll(id, session string) (string, share.ProcessError) {
	for i := 0; i < 20; i++ {
		_, body, err := d.http.Do("GET", d.receiver+"/status?queueId="+id+"&session="+session, nil)
		if err != nil {
			return "", share.NewProcessError(500, err.Error())
		}
		var ans map[string]any
		if json.Unmarshal(body, &ans) != nil {
			return "", share.NewProcessError(500, "bad status")
		}
		status := str(ans["status"])
		if status != "new" && status != "processing" {
			return status, nil
		}
	}
	return "processing", nil
}

func (d *DataPlugin) postJSON(url string, body []byte) (map[string]any, share.ProcessError) {
	_, resp, err := d.http.Do("POST", url, body)
	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	var ans map[string]any
	if json.Unmarshal(resp, &ans) != nil {
		return nil, share.NewProcessError(500, "bad accept")
	}
	return ans, nil
}

func err900() *share.Result {
	return share.NewSingleResultWithData(map[string]any{
		"ck_id":    nil,
		"cv_error": map[string]any{"900": []any{}},
	})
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

func (p httpPoster) Do(method, url string, body []byte) (int, []byte, error) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, r)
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
