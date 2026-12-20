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
	"typeStorage": {Name: "Тип хранилища", Type: plugin.ParamString},
	"dirPath":     {Name: "Папка", Type: plugin.ParamString},
	"dirColumn":   {Name: "Колонка папки", Type: plugin.ParamString},
	"dirDefault":  {Name: "Папка по умолчанию", Type: plugin.ParamString},
	"s3Bucket":    {Name: "Корзина S3", Type: plugin.ParamString},
	"s3Url":       {Name: "Адрес S3", Type: plugin.ParamString},
	"s3KeyId":     {Name: "Id key S3", Type: plugin.ParamString},
	"s3SecretKey": {Name: "Secret key S3", Type: plugin.ParamPassword},
	"finalOut":    {Name: "Final out", Type: plugin.ParamBoolean},
	"keyFilePath": {Name: "Путь ключа файла", Type: plugin.ParamString},
}
