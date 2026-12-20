package main

import (
	"encoding/json"
	"fmt"
	"share"
	"share/error_gate"
	"share/plugin"
)

func reset(ctx *plugin.Context, name string) ([]map[string]any, share.ProcessError) {
	jsonObj, ok := requestJSON(ctx)
	if !ok {
		return nil, error_gate.JSON_PARSE
	}
	data, _ := jsonObj["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
	}
	id := fmt.Sprint(data["ck_id"])
	contextName := fmt.Sprint(data["ck_context"])
	if data["ck_context"] == nil {
		contextName = ""
	}
	payload, _ := json.Marshal(map[string]any{
		"name":        id,
		"nameContext": contextName,
	})
	switch name {
	case "gtresetprovider":
		if err := share.DropProvider(contextName, id); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		_ = share.BroadcastCluster("reloadProvider", payload)
	case "gtresetallprovider":
		if err := share.DropContextProviders(contextName); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		_ = share.BroadcastCluster("reloadAllProvider", payload)
	case "gtresetconfig", "gtresetdefaultconfig":
		if err := share.ReloadContext(id); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		_ = share.BroadcastCluster("reloadContext", payload)
	case "gtresetallconfig":
		if arr, ok := share.GetConfig().GetConfigArray("plugin.context"); ok {
			for _, conf := range arr {
				ctxName := firstString(conf, "name", "ck_id")
				if ctxName == "" {
					continue
				}
				if err := share.ReloadContext(ctxName); err != nil {
					return nil, share.NewProcessError(500, err.Error())
				}
			}
		}
		_ = share.BroadcastCluster("reloadAllContext", payload)
	}
	return []map[string]any{{"ck_id": data["ck_id"], "cv_error": nil}}, nil
}
