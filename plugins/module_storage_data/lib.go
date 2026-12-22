package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"share"
	"share/plugin"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var Plugin = plugin.NewNullInitDataPlugin("module_storage", NewPlugin)

type objectStore interface {
	Put(key string, body []byte) error
	Del(key string) error
}

type DataPlugin struct {
	plugin.DataPlugin
	kind     string
	root     string
	bucket   string
	endpoint string
	key      string
	secret   string
	store    objectStore
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param), kind: "dir"}
	if param == nil {
		return pl, nil
	}
	if s, ok := param.GetString("typeStorage"); ok && s != "" {
		pl.kind = s
	}
	if s, ok := param.GetString("path"); ok {
		pl.root = s
	}
	if s, ok := param.GetString("s3Bucket"); ok {
		pl.bucket = s
	}
	if s, ok := param.GetString("s3Url"); ok {
		pl.endpoint = s
	}
	if s, ok := param.GetString("s3KeyId"); ok {
		pl.key = s
	}
	if s, ok := param.GetString("s3SecretKey"); ok {
		pl.secret = s
	}
	return pl, nil
}

func (d *DataPlugin) BeforeQueryExecutePerform(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "BeforeQueryExecutePerform")
	raw := jsonText(ctx)
	if ctx.Action == plugin.UploadAction {
		if strings.TrimSpace(raw) == "" {
			return nil, share.NewProcessError(-1, "параметр json не найден")
		}
		files := uploadFiles(ctx)
		if len(files) == 0 {
			return nil, share.NewProcessError(-1, "тело файла не найдено")
		}
		doc := parseJSON(raw)
		data, _ := doc["data"].(map[string]any)
		if data == nil {
			data = map[string]any{}
			doc["data"] = data
		}
		for _, f := range files {
			if err := d.install(f.Body, data); err != nil {
				return nil, share.NewProcessError(-1, err.Error())
			}
		}
		b, _ := json.Marshal(doc)
		(*ctx.Query.GetInput())["json"] = string(b)
		return nil, nil
	}
	if ctx.Action == plugin.SingleAction {
		doc := parseJSON(raw)
		action, _ := nested(doc, "service", "cv_action")
		if !strings.EqualFold(action, "D") {
			return nil, nil
		}
		name, _ := nested(doc, "data", "cv_name")
		ver, _ := nested(doc, "data", "cv_version")
		key := "/" + name + "/" + ver
		if err := d.del(key); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		return nil, nil
	}
	return nil, nil
}

func (d *DataPlugin) install(body []byte, data map[string]any) error {
	r, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return err
	}
	cfgText, err := zipText(r, "config.json")
	if err != nil || strings.TrimSpace(cfgText) == "" {
		return errSkip("Not found config.json")
	}
	var cfg struct {
		Name       string   `json:"name"`
		Version    string   `json:"version"`
		VersionAPI string   `json:"versionapi"`
		Manifest   string   `json:"manifest"`
		Files      []string `json:"files"`
	}
	if err = json.Unmarshal([]byte(cfgText), &cfg); err != nil {
		return err
	}
	base := "/" + cfg.Name + "/" + cfg.Version
	_ = d.del(base)
	for _, item := range cfg.Files {
		entry := strings.TrimPrefix(item, "/")
		b, err := zipBytes(r, entry)
		if err != nil {
			return err
		}
		if err = d.put(base+item, b); err != nil {
			return err
		}
	}
	if err = d.put(base+"/module.zip", body); err != nil {
		return err
	}
	manifest := ""
	if cfg.Manifest != "" {
		manifest, _ = zipText(r, strings.TrimPrefix(cfg.Manifest, "/"))
	}
	data["cv_name"] = cfg.Name
	data["cv_version"] = cfg.Version
	data["cv_version_api"] = cfg.VersionAPI
	data["cc_manifest"] = manifest
	data["cc_config"] = cfgText
	return nil
}

type errSkip string

func (e errSkip) Error() string { return string(e) }

func zipText(r *zip.Reader, name string) (string, error) {
	b, err := zipBytes(r, name)
	return string(b), err
}

func zipBytes(r *zip.Reader, name string) ([]byte, error) {
	for _, f := range r.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		return b, err
	}
	return nil, errSkip("missing " + name)
}

func (d *DataPlugin) put(name string, body []byte) error {
	name = strings.TrimPrefix(name, "/")
	if d.kind == "dir" && d.store == nil {
		path := filepath.Join(d.root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, body, 0o644)
	}
	st, err := d.client()
	if err != nil {
		return err
	}
	return st.Put(name, body)
}

func (d *DataPlugin) del(key string) error {
	if d.kind == "dir" && d.store == nil {
		return os.RemoveAll(filepath.Join(d.root, filepath.FromSlash(strings.TrimPrefix(key, "/"))))
	}
	st, err := d.client()
	if err != nil {
		return err
	}
	return st.Del(strings.TrimPrefix(key, "/"))
}

func (d *DataPlugin) client() (objectStore, error) {
	if d.store != nil {
		return d.store, nil
	}
	return newMinio(d.endpoint, d.key, d.secret, d.bucket)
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
		if name != "" {
			out = append(out, upFile{Name: name, Body: body})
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
