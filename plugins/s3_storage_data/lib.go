package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"share"
	"share/plugin"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var Plugin = plugin.NewNullInitDataPlugin("s3_storage", NewPlugin)

type objectStore interface {
	Put(key string, body []byte, name, ctype string) error
	Get(key string) (body []byte, name, ctype string, err error)
	Del(key string) error
}

type DataPlugin struct {
	plugin.DataPlugin
	bucket    string
	dirColumn string
	dir       string
	endpoint  string
	key       string
	secret    string
	store     objectStore
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param), dirColumn: "cv_dir"}
	if param != nil {
		if s, ok := param.GetString("bucket"); ok {
			pl.bucket = s
		}
		if s, ok := param.GetString("dirColumn"); ok && s != "" {
			pl.dirColumn = s
		}
		if s, ok := param.GetString("dir"); ok {
			pl.dir = s
		}
		if s, ok := param.GetString("s3Url"); ok {
			pl.endpoint = s
		}
		if s, ok := param.GetString("keyId"); ok {
			pl.key = s
		}
		if s, ok := param.GetString("secretKey"); ok {
			pl.secret = s
		}
	}
	return pl, nil
}

func (d *DataPlugin) client() (objectStore, error) {
	if d.store != nil {
		return d.store, nil
	}
	return newMinio(d.endpoint, d.key, d.secret, d.bucket)
}

func (d *DataPlugin) BeforeQueryExecutePerform(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "BeforeQueryExecutePerform")
	raw := jsonText(ctx)
	doc := parseJSON(raw)
	if ctx.Action == plugin.UploadAction {
		if strings.TrimSpace(raw) == "" {
			return nil, share.NewProcessError(-1, "параметр json не найден")
		}
		files := uploadFiles(ctx)
		if len(files) == 0 {
			return nil, share.NewProcessError(-1, "тело файла не найдено")
		}
		st, err := d.client()
		if err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		data, _ := doc["data"].(map[string]any)
		if data == nil {
			data = map[string]any{}
			doc["data"] = data
		}
		var rows []any
		for _, f := range files {
			id := str(data["cv_file_guid"])
			if id == "" {
				id = newID()
			}
			dir := str(data[d.dirColumn])
			if dir == "" {
				if master, ok := doc["master"].(map[string]any); ok {
					dir = str(master[d.dirColumn])
				}
			}
			if dir == "" {
				dir = d.dir
			}
			key := id
			if dir != "" {
				key = dir + "/" + id
			}
			mime := f.Mime
			if mime == "" {
				mime = "application/octet-stream"
			}
			if err = st.Put(key, f.Body, f.Name, mime); err != nil {
				return nil, share.NewProcessError(500, err.Error())
			}
			data["cv_file_guid"] = id
			data["upload_file"] = map[string]any{
				"key": id, "size": len(f.Body), "mimeType": mime, "nameFile": f.Name, "pathFile": dir,
			}
			ctx.Params["_s3_key"] = key
			rows = append(rows, map[string]any{"ck_id": id, "cv_error": nil})
		}
		b, _ := json.Marshal(doc)
		(*ctx.Query.GetInput())["json"] = string(b)
		if strings.TrimSpace(ctx.Query.GetBody()) == "" {
			return share.NewArrayResultWithData(rows), nil
		}
		return nil, nil
	}
	if ctx.Action == plugin.SingleAction {
		if strings.TrimSpace(raw) == "" {
			return nil, share.NewProcessError(-1, "параметр json не найден")
		}
		action, _ := nested(doc, "service", "cv_action")
		if !strings.EqualFold(action, "D") {
			return nil, nil
		}
		id, _ := nested(doc, "data", "cv_file_guid")
		dir, _ := nested(doc, "data", d.dirColumn)
		if dir == "" {
			dir = d.dir
		}
		key := id
		if dir != "" {
			key = dir + "/" + id
		}
		st, err := d.client()
		if err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		if err = st.Del(key); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		return nil, nil
	}
	if ctx.Action == plugin.DownloadAction || ctx.Action == plugin.RawAction {
		if strings.TrimSpace(raw) == "" {
			return nil, nil
		}
		id, _ := nested(doc, "data", "cv_file_guid")
		if id == "" {
			return nil, share.NewProcessError(-1, "cv_file_guid")
		}
		dir, _ := nested(doc, "data", d.dirColumn)
		if dir == "" {
			dir = d.dir
		}
		key := id
		if dir != "" {
			key = dir + "/" + id
		}
		st, err := d.client()
		if err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		body, name, ctype, err := st.Get(key)
		if err != nil {
			return share.NewSingleResultWithData(map[string]any{
				"ck_id":      "",
				"jt_message": map[string]any{"error": []any{[]any{err.Error()}}},
			}), nil
		}
		return share.NewSingleResultWithData(map[string]any{
			"filedata": body,
			"filename": name,
			"filetype": ctype,
			"size":     len(body),
		}), nil
	}
	return nil, nil
}

func (d *DataPlugin) AfterQueryExecutePerform(ctx *plugin.Context, result *share.Result) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "AfterQueryExecutePerform")
	key, _ := ctx.Params["_s3_key"].(string)
	if key == "" || result == nil || result.Result == nil || result.Code == share.Break {
		return nil, nil
	}
	var rows []any
	bad := false
	for item := range result.Result {
		rows = append(rows, item)
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if row["cv_error"] != nil && row["cv_error"] != "" {
			bad = true
		}
	}
	if bad {
		if st, err := d.client(); err == nil {
			_ = st.Del(key)
		}
	}
	return share.NewArrayResultWithData(rows), nil
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

type minioStore struct {
	cl     *minio.Client
	bucket string
}

func newMinio(endpoint, key, secret, bucket string) (*minioStore, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	host := u.Host
	if host == "" {
		host = endpoint
	}
	cl, err := minio.New(host, &minio.Options{
		Creds:        credentials.NewStaticV4(key, secret, ""),
		Secure:       u.Scheme == "https",
		Region:       "us-east-1",
		BucketLookup: minio.BucketLookupPath,
	})
	if err != nil {
		return nil, err
	}
	return &minioStore{cl: cl, bucket: bucket}, nil
}

func (m *minioStore) Put(key string, body []byte, name, ctype string) error {
	_, err := m.cl.PutObject(context.Background(), m.bucket, key, bytes.NewReader(body), int64(len(body)), minio.PutObjectOptions{
		ContentType:  ctype,
		UserMetadata: map[string]string{"originalfilename": url.QueryEscape(name)},
	})
	return err
}

func (m *minioStore) Get(key string) ([]byte, string, string, error) {
	obj, err := m.cl.GetObject(context.Background(), m.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", "", err
	}
	defer obj.Close()
	info, err := obj.Stat()
	if err != nil {
		return nil, "", "", err
	}
	buf := new(bytes.Buffer)
	if _, err = buf.ReadFrom(obj); err != nil {
		return nil, "", "", err
	}
	name, _ := url.QueryUnescape(info.UserMetadata["Originalfilename"])
	if name == "" {
		name, _ = url.QueryUnescape(info.UserMetadata["originalfilename"])
	}
	return buf.Bytes(), name, info.ContentType, nil
}

func (m *minioStore) Del(key string) error {
	return m.cl.RemoveObject(context.Background(), m.bucket, key, minio.RemoveObjectOptions{})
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

type upFile struct {
	Name string
	Mime string
	Body []byte
}

func uploadFiles(ctx *plugin.Context) []upFile {
	raw, ok := ctx.Params["files"].([]any)
	if !ok {
		return nil
	}
	var out []upFile
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		body, _ := m["body"].([]byte)
		mime, _ := m["mime"].(string)
		if name != "" {
			out = append(out, upFile{Name: name, Mime: mime, Body: body})
		}
	}
	return out
}
