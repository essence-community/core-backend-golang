package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/url"
	"share"
	"share/db"
	"share/plugin"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var Plugin = plugin.NewNullInitDataPlugin("patcher", NewPlugin)

type blobStore interface {
	Put(key string, body []byte) error
	Get(key string) ([]byte, error)
	Del(key string) error
}

type DataPlugin struct {
	plugin.DataPlugin
	files blobStore
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param), files: mapStore{obj: map[string][]byte{}}}
	if param == nil {
		return pl, nil
	}
	endpoint, _ := param.GetString("s3Url")
	if endpoint == "" {
		return pl, nil
	}
	bucket, _ := param.GetString("s3Bucket")
	key, _ := param.GetString("s3KeyId")
	secret, _ := param.GetString("s3SecretKey")
	st, err := newMinio(endpoint, key, secret, bucket)
	if err != nil {
		return nil, err
	}
	pl.files = st
	return pl, nil
}

func (d *DataPlugin) BeforeQueryExecutePerform(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "BeforeQueryExecutePerform")
	raw := jsonText(ctx)
	if strings.TrimSpace(raw) == "" {
		return nil, share.NewProcessError(-1, "параметр json не найден")
	}
	doc := parseJSON(raw)
	action, _ := nested(doc, "service", "cv_action")
	if ctx.Action == plugin.SingleAction && strings.EqualFold(action, "D") {
		id, _ := nested(doc, "data", "ck_id")
		if err := d.files.Del(id); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		return share.NewSingleResultWithData(map[string]any{"ck_id": id}), nil
	}
	if (ctx.Action == plugin.DownloadAction || ctx.Action == plugin.RawAction) && action == "download" {
		id, _ := nested(doc, "data", "ck_id")
		body, err := d.files.Get(id)
		if err != nil {
			return nil, share.NewProcessError(404, err.Error())
		}
		return share.NewSingleResultWithData(map[string]any{
			"ck_id": id, "filedata": body, "filename": id + ".zip", "filetype": "application/zip",
		}), nil
	}
	if ctx.Action != plugin.DownloadAction && ctx.Action != plugin.RawAction {
		return nil, nil
	}
	folder, dbName := "meta", "core"
	switch action {
	case "integration":
		folder, dbName = "integr", "core_integr"
	case "auth":
		folder, dbName = "user", "core_auth"
	case "report":
		folder, dbName = "report", "core_report"
	}
	conn := ctx.Query.GetConnection()
	if conn == nil || *conn == nil {
		return nil, share.NewProcessError(500, "нет соединения")
	}
	zipBody, err := buildZip(ctx.Ctx, *conn, folder, dbName, doc)
	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	id := newID()
	name := "Patch_" + time.Now().Format("20060102_150405") + ".zip"
	if err = d.files.Put(id, zipBody); err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	data, _ := doc["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
		doc["data"] = data
	}
	data["ck_id"] = id
	data["cv_file_name"] = name
	data["cn_size"] = len(zipBody)
	if svc, ok := doc["service"].(map[string]any); ok {
		svc["cv_action"] = "I"
	}
	rawJSON, _ := json.Marshal(doc)
	q := db.NewQuery(ctx.Query.GetBody())
	in := map[string]any{}
	for k, v := range *ctx.Query.GetInput() {
		in[k] = v
	}
	in["json"] = string(rawJSON)
	q.SetInput(in)
	if _, err = (*conn).HandleArrayWithQuery(ctx.Ctx, q, db.NewOptionHandler()); err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	return share.NewSingleResultWithData(map[string]any{
		"filedata": zipBody,
		"filename": name,
		"filetype": "application/zip",
	}), nil
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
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

type mapStore struct{ obj map[string][]byte }

func (m mapStore) Put(key string, body []byte) error {
	m.obj[key] = append([]byte(nil), body...)
	return nil
}
func (m mapStore) Get(key string) ([]byte, error) { return m.obj[key], nil }
func (m mapStore) Del(key string) error           { delete(m.obj, key); return nil }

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
func (m *minioStore) Get(key string) ([]byte, error) {
	obj, err := m.cl.GetObject(context.Background(), m.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()
	return io.ReadAll(obj)
}
func (m *minioStore) Del(key string) error {
	return m.cl.RemoveObject(context.Background(), m.bucket, key, minio.RemoveObjectOptions{})
}
