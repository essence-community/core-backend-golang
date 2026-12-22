package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"share"
	"share/plugin"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var Plugin = plugin.NewNullInitDataPlugin("assets_storage", NewPlugin)

type objectStore interface {
	Put(key string, body []byte) error
	Get(key string) ([]byte, error)
	Del(key string) error
}

type DataPlugin struct {
	plugin.DataPlugin
	kind      string
	dirPath   string
	dirColumn string
	dirDef    string
	bucket    string
	endpoint  string
	keyID     string
	secret    string
	final     bool
	keyPath   string
	store     objectStore
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{
		DataPlugin: plugin.NewNullDataPlugin(name, param),
		kind:       "dir",
		dirColumn:  "cv_dir",
		keyPath:    "ck_id",
	}
	if param == nil {
		return pl, nil
	}
	if s, ok := param.GetString("typeStorage"); ok && s != "" {
		pl.kind = s
	}
	if s, ok := param.GetString("dirPath"); ok {
		pl.dirPath = s
	}
	if s, ok := param.GetString("dirColumn"); ok && s != "" {
		pl.dirColumn = s
	}
	if s, ok := param.GetString("dirDefault"); ok {
		pl.dirDef = s
	}
	if s, ok := param.GetString("s3Bucket"); ok {
		pl.bucket = s
	}
	if s, ok := param.GetString("s3Url"); ok {
		pl.endpoint = s
	}
	if s, ok := param.GetString("s3KeyId"); ok {
		pl.keyID = s
	}
	if s, ok := param.GetString("s3SecretKey"); ok {
		pl.secret = s
	}
	if b, ok := param.GetBool("finalOut"); ok {
		pl.final = b
	}
	if s, ok := param.GetString("keyFilePath"); ok && s != "" {
		pl.keyPath = s
	}
	return pl, nil
}

func (d *DataPlugin) BeforeQueryExecutePerform(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "BeforeQueryExecutePerform")
	raw, _ := (*ctx.Query.GetInput())["json"].(string)
	doc := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &doc)
	dir := d.dirOf(ctx, doc)
	if d.final && (strings.EqualFold(actionOf(doc), "D") || strings.EqualFold(ctx.Method, "DELETE")) {
		key := d.fileKey(ctx, nil)
		if key != "" {
			_ = d.del(joinKey(dir, key))
		}
		return share.NewSingleResultWithData(map[string]any{"ck_id": key}), nil
	}
	files := uploadFiles(ctx)
	if len(files) == 0 {
		return nil, nil
	}
	var saved []map[string]any
	for _, f := range files {
		id := newID()
		if err := d.put(joinKey(dir, id), f.Body); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		mime := f.Mime
		if mime == "" {
			mime = "application/octet-stream"
		}
		field := f.Field
		if field == "" {
			field = "file"
		}
		saved = append(saved, map[string]any{
			"key": id, "dir": dir, "nameField": field, "nameFile": f.Name, "mimeType": mime, "size": len(f.Body),
		})
	}
	if d.final {
		rows := make([]any, 0, len(saved))
		for _, item := range saved {
			rows = append(rows, map[string]any{"ck_id": item["key"]})
		}
		return share.NewArrayResultWithData(rows), nil
	}
	for _, item := range saved {
		field := item["nameField"].(string)
		if data, ok := doc["data"].(map[string]any); ok {
			data[field] = appendList(data[field], item)
			doc["data"] = data
		} else if len(doc) > 0 {
			data = map[string]any{field: item}
			doc["data"] = data
		} else {
			(*ctx.Query.GetInput())[field] = item
		}
	}
	if len(doc) > 0 {
		b, _ := json.Marshal(doc)
		(*ctx.Query.GetInput())["json"] = string(b)
	}
	return nil, nil
}

func (d *DataPlugin) AfterQueryExecutePerform(ctx *plugin.Context, result *share.Result) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "AfterQueryExecutePerform")
	raw, _ := (*ctx.Query.GetInput())["json"].(string)
	doc := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &doc)
	dir := d.dirOf(ctx, doc)
	if ctx.Action == plugin.DownloadAction || ctx.Action == plugin.RawAction {
		var rows []any
		if result != nil && result.Result != nil && result.Code != share.Break {
			for item := range result.Result {
				rows = append(rows, item)
			}
		}
		key := d.fileKey(ctx, rows)
		if key == "" {
			return nil, share.NewProcessError(-1, "file")
		}
		body, err := d.get(joinKey(dir, key))
		if err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		return share.NewSingleResultWithData(map[string]any{
			"filedata": body,
			"filename": key,
			"filetype": "application/octet-stream",
		}), nil
	}
	if strings.EqualFold(actionOf(doc), "D") || strings.EqualFold(ctx.Method, "DELETE") {
		if key := d.fileKey(ctx, nil); key != "" {
			_ = d.del(joinKey(dir, key))
		}
	}
	return nil, nil
}

func (d *DataPlugin) dirOf(ctx *plugin.Context, doc map[string]any) string {
	for _, col := range strings.Split(d.dirColumn, ",") {
		col = strings.TrimSpace(col)
		if s, ok := (*ctx.Query.GetInput())[col].(string); ok && s != "" {
			return s
		}
		if data, ok := doc["data"].(map[string]any); ok {
			if s, ok := data[col].(string); ok && s != "" {
				return s
			}
		}
	}
	return d.dirDef
}

func (d *DataPlugin) fileKey(ctx *plugin.Context, rows []any) string {
	col := d.keyPath
	if i := strings.LastIndex(col, "."); i >= 0 {
		col = col[i+1:]
	}
	if s, ok := (*ctx.Query.GetInput())[col].(string); ok && s != "" {
		return s
	}
	for _, item := range rows {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if s, ok := row[col].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func joinKey(dir, id string) string {
	if dir == "" {
		return id
	}
	return dir + "/" + id
}

func actionOf(doc map[string]any) string {
	svc, _ := doc["service"].(map[string]any)
	s, _ := svc["cv_action"].(string)
	return s
}

func appendList(cur any, item map[string]any) any {
	switch v := cur.(type) {
	case []any:
		return append(v, item)
	case nil:
		return item
	default:
		return []any{v, item}
	}
}

func (d *DataPlugin) del(key string) error {
	if d.kind == "dir" && d.store == nil {
		return os.Remove(filepath.Join(d.dirPath, filepath.FromSlash(key)))
	}
	st, err := d.client()
	if err != nil {
		return err
	}
	return st.Del(key)
}

func (d *DataPlugin) put(key string, body []byte) error {
	if d.kind == "dir" && d.store == nil {
		path := filepath.Join(d.dirPath, filepath.FromSlash(key))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, body, 0o644)
	}
	st, err := d.client()
	if err != nil {
		return err
	}
	return st.Put(key, body)
}

func (d *DataPlugin) get(key string) ([]byte, error) {
	if d.kind == "dir" && d.store == nil {
		return os.ReadFile(filepath.Join(d.dirPath, filepath.FromSlash(key)))
	}
	st, err := d.client()
	if err != nil {
		return nil, err
	}
	return st.Get(key)
}

func (d *DataPlugin) client() (objectStore, error) {
	if d.store != nil {
		return d.store, nil
	}
	return newMinio(d.endpoint, d.keyID, d.secret, d.bucket)
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type upFile struct {
	Name  string
	Field string
	Mime  string
	Body  []byte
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
		field, _ := m["field"].(string)
		mime, _ := m["mime"].(string)
		if name != "" {
			out = append(out, upFile{Name: name, Field: field, Mime: mime, Body: body})
		}
	}
	return out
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

func (m *minioStore) Put(key string, body []byte) error {
	_, err := m.cl.PutObject(context.Background(), m.bucket, key, bytes.NewReader(body), int64(len(body)), minio.PutObjectOptions{})
	return err
}

func (m *minioStore) Del(key string) error {
	return m.cl.RemoveObject(context.Background(), m.bucket, key, minio.RemoveObjectOptions{})
}

func (m *minioStore) Get(key string) ([]byte, error) {
	obj, err := m.cl.GetObject(context.Background(), m.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()
	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(obj)
	return buf.Bytes(), err
}
