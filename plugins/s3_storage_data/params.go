package main

import "share/plugin"

func init() {
	p, ok := Plugin.(*plugin.NullInitPlugin)
	if !ok {
		return
	}
	p.SetParamsInfo(pluginParams)
}

var pluginParams = plugin.ParamsInfo{
	"bucket":    {Name: "Наименование корзины", Type: plugin.ParamString, Required: true},
	"dirColumn": {Name: "Колонка папки", Type: plugin.ParamString, Default: "cv_dir"},
	"dir":       {Name: "Папка S3 Storage", Type: plugin.ParamString},
	"s3Url":     {Name: "Адрес S3 Storage", Type: plugin.ParamString, Required: true},
	"keyId":     {Name: "Id key S3 Storage", Type: plugin.ParamString, Required: true},
	"secretKey": {Name: "Secret key S3 Storage", Type: plugin.ParamPassword, Required: true},
}
