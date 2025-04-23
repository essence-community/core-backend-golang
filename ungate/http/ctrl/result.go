package ctrl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"share"
	"share/plugin"
	"share/utils"
	"share/value"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func HandleResult(ctx *gin.Context, rctx *RouterContext, res *share.Result, context *plugin.Context) (err error) {
	newRes := res
	if conn := context.Query.GetConnection(); conn != nil {
		r := share.NewResultWithCode(res.Code)
		newRes = &r
		go func() {
			for val := range res.Result {
				r.Result <- val
			}
			close(r.Result)
			(*conn).Commit()
			(*conn).Release()
		}()
	}
	if context.Session != nil && context.Session.IsNew {
		context.ResponseHeaders.Add(
			share.HEADER_NAME_SET_COOKIE,
			context.Session.CreateCookie(rctx.SessionStore.Cookie, rctx.SessionStore.SecretCookie).String(),
		)
	}
	switch newRes.Code {
	case share.Break:
		err = HandleBreakResult(ctx, rctx, newRes, context)
	case share.Success:
		err = HandleSuccessResult(ctx, rctx, newRes, context)
	case share.Error:
		err = HandleErrorResult(ctx, rctx, newRes, context)
	default:
		err = fmt.Errorf("%v", "Not Found")
	}
	if !rctx.SkipAccessLog {
		context.Logger.Info().Msgf("execute %s", time.Since(context.StartRequest).String())
	}

	return
}

func HandleBreakResult(ctx *gin.Context, rctx *RouterContext, res *share.Result, context *plugin.Context) error {
	w := ctx.Writer
	for key, arr := range context.ResponseHeaders {
		for _, val := range arr {
			w.Header().Add(key, val)
		}
	}
	w.WriteHeader(context.ResponseCode)
	w.(http.Flusher).Flush()
	for {
		val, ok := <-res.Result
		if !ok {
			w.(http.Flusher).Flush()
			break
		}
		switch v := val.(type) {
		case []byte:
			w.Write(v)
		case string:
			w.WriteString(v)
		}
		w.(http.Flusher).Flush()
	}
	return nil
}

func jsonErrorResult(err error, context *plugin.Context, metaData map[string]any) []byte {
	code := 500
	switch val := err.(type) {
	case *share.GateError:
		code = val.Code
	case share.ProcessError:
		code = val.GetCode()
	}
	merr := make(map[string]any)
	merr["success"] = false
	merr["err_code"] = code
	merr["err_text"] = err.Error()
	merr["metaData"] = metaData
	if buf, err := json.Marshal(merr); err == nil {
		return buf
	}
	var buffer bytes.Buffer
	buffer.WriteString(`{"success":false,"err_code":` + strconv.Itoa(code) + `,"err_text":"Unknown Exception","metaData":{"`)
	buffer.WriteString(share.REQUEST_ID_KEY)
	buffer.WriteString(`":"`)
	buffer.WriteString(context.RequestID.String())
	buffer.WriteString(`","`)
	buffer.WriteString(share.RESPONSE_TIME_KEY)
	buffer.WriteString(`":`)
	buffer.WriteString(time.Since(context.StartRequest).String())
	buffer.WriteString(`}}`)
	return buffer.AvailableBuffer()
}

func handleValue(val any, rctx *RouterContext) any {
	switch v := val.(type) {
	case time.Time:
		return value.ValueTime{
			Time:     v,
			Location: rctx.TimeZone,
			Format:   rctx.DateFormat,
		}
	case map[string]any:
		res := make(map[string]any, len(v))
		for key, val := range v {
			res[key] = handleValue(val, rctx)
		}
		return res
	case []any:
		res := make([]any, len(v))
		for key, val := range v {
			res[key] = handleValue(val, rctx)
		}
		return res
	default:
		return v
	}
}

func HandleSuccessJsonResult(ctx *gin.Context, rctx *RouterContext, res *share.Result, context *plugin.Context) error {
	w := ctx.Writer
	for key, arr := range context.ResponseHeaders {
		for _, val := range arr {
			w.Header().Add(key, val)
		}
	}
	w.Header().Set(share.HEADER_NAME_CONTENT_TYPE, share.JSON_CONTENT_TYPE)
	w.WriteHeader(context.ResponseCode)
	w.(http.Flusher).Flush()
	index := 0
	metaData := make(map[string]any)
	metaData[share.REQUEST_ID_KEY] = context.RequestID.String()
	for key, val := range context.ResponseMetadata {
		metaData[key] = handleValue(val, rctx)
	}
	for key, val := range res.Metadata {
		metaData[key] = handleValue(val, rctx)
	}

	val, ok := <-res.Result
	if !ok {
		metaData[share.TOTAL_KEY] = index
		metaData[share.RESPONSE_TIME_KEY] = time.Since(context.StartRequest).String()
		buf, err := json.Marshal(metaData)
		if err != nil {
			w.Write(jsonErrorResult(err, context, metaData))
			w.(http.Flusher).Flush()
			return nil
		}
		w.WriteString(`{"success":true,"data":[],"metaData":`)
		w.Write(buf)
		w.WriteString("}")
		w.(http.Flusher).Flush()
		return nil
	}
	buf, err := json.Marshal(handleValue(val, rctx))
	if err != nil {
		metaData[share.TOTAL_KEY] = index
		metaData[share.RESPONSE_TIME_KEY] = time.Since(context.StartRequest).String()
		w.Write(jsonErrorResult(err, context, metaData))
		w.(http.Flusher).Flush()
		return nil
	}
	index += 1
	w.WriteString(`{"success":true,"data":[`)
	w.Write(buf)
	w.(http.Flusher).Flush()
	for {
		val, ok := <-res.Result
		if !ok {
			metaData[share.TOTAL_KEY] = index
			metaData[share.RESPONSE_TIME_KEY] = time.Since(context.StartRequest).String()
			buf, err := json.Marshal(metaData)
			if err != nil {
				w.WriteString(`],"metaData":{"`)
				w.WriteString(share.REQUEST_ID_KEY)
				w.WriteString(`":"`)
				w.WriteString(context.RequestID.String())
				w.WriteString(`","`)
				w.WriteString(share.RESPONSE_TIME_KEY)
				w.WriteString(`":`)
				w.WriteString(time.Since(context.StartRequest).String())
				w.WriteString(`}}`)
				w.(http.Flusher).Flush()
				return nil
			}
			w.WriteString(`],"metaData":`)
			w.Write(buf)
			w.WriteString("}")
			w.(http.Flusher).Flush()
			break
		}
		buf, err := json.Marshal(handleValue(val, rctx))
		if err != nil {
			continue
		}
		index += 1
		w.WriteString(",")
		w.Write(buf)
		w.(http.Flusher).Flush()
	}
	return nil
}

func HandleSuccessDownloadResult(ctx *gin.Context, rctx *RouterContext, res *share.Result, context *plugin.Context) error {
	for key, arr := range context.ResponseHeaders {
		for _, val := range arr {
			ctx.Writer.Header().Add(key, val)
		}
	}
	val, ok := <-res.Result

	if !ok {
		ctx.Writer.Header().Set(share.HEADER_NAME_CONTENT_DISPOSITION, `attachment; filename="`+utils.EscapeQuotes(share.ERROR_FILE_NAME)+`"`)
		ctx.Data(context.ResponseCode, share.ERROR_FILE_MIME, []byte("Not found"))
		return nil
	}
	share.ReadResult(res)
	switch value := val.(type) {
	case map[string]any:
		filename := share.FILE_DEFAULT_NAME
		filemime := share.FILE_CONTENT_TYPE
		var filedata []byte
		if val, ok := value[share.FILE_NAME_COLUMN]; ok {
			if name, ok := val.(string); ok {
				filename = name
			}
		}
		if val, ok := value[share.FILE_MIME_COLUMN]; ok {
			if name, ok := val.(string); ok {
				filemime = name
			}
		}
		if val, ok := value[share.FILE_DATA_COLUMN]; ok {
			switch data := val.(type) {
			case string:
				filedata = []byte(data)
			case []byte:
				filedata = data
			default:
				filedata, _ = json.Marshal(data)
			}
		} else {
			ctx.Writer.Header().Set(share.HEADER_NAME_CONTENT_DISPOSITION, `attachment; filename="`+utils.EscapeQuotes(share.ERROR_FILE_NAME)+`"`)
			ctx.Data(context.ResponseCode, share.ERROR_FILE_MIME, []byte("Not found"))
			return nil
		}
		if utils.IsASCII(filename) {
			ctx.Writer.Header().Set("Content-Disposition", `attachment; filename="`+utils.EscapeQuotes(filename)+`"`)
		} else {
			ctx.Writer.Header().Set("Content-Disposition", `attachment; filename*=UTF-8''`+url.QueryEscape(filename))
		}
		ctx.Data(context.ResponseCode, filemime, filedata)
		return nil
	default:
		ctx.Writer.Header().Set(share.HEADER_NAME_CONTENT_DISPOSITION, `attachment; filename="`+utils.EscapeQuotes(share.ERROR_FILE_NAME)+`"`)
		ctx.Data(context.ResponseCode, share.ERROR_FILE_MIME, []byte("Not found"))
		return nil
	}
}

func HandleSuccessRawResult(ctx *gin.Context, rctx *RouterContext, res *share.Result, context *plugin.Context) error {
	for key, arr := range context.ResponseHeaders {
		for _, val := range arr {
			ctx.Writer.Header().Add(key, val)
		}
	}
	val, ok := <-res.Result
	if !ok {
		ctx.Data(context.ResponseCode, share.FILE_CONTENT_TYPE, []byte("Not found"))
		return nil
	}
	share.ReadResult(res)
	switch value := val.(type) {
	case map[string]any:
		filemime := share.FILE_CONTENT_TYPE
		filedata := []byte("Not found")
		if val, ok := value[share.FILE_MIME_COLUMN]; ok {
			if name, ok := val.(string); ok {
				filemime = name
			}
		}
		if val, ok := value[share.FILE_DATA_COLUMN]; ok {
			switch data := val.(type) {
			case string:
				filedata = []byte(data)
			case []byte:
				filedata = data
			default:
				filedata, _ = json.Marshal(data)
			}
		} else {
			ctx.Data(context.ResponseCode, share.ERROR_FILE_MIME, []byte("Not found"))
		}
		ctx.Data(context.ResponseCode, filemime, filedata)
		return nil
	default:
		ctx.Writer.Header().Set(share.HEADER_NAME_CONTENT_DISPOSITION, `attachment; filename="`+utils.EscapeQuotes(share.ERROR_FILE_NAME)+`"`)
		ctx.Data(context.ResponseCode, share.FILE_CONTENT_TYPE, []byte("Not found"))
		return nil
	}
}

func HandleSuccessResult(ctx *gin.Context, rctx *RouterContext, res *share.Result, context *plugin.Context) error {
	switch context.Action {
	case plugin.DownloadAction:
		return HandleSuccessDownloadResult(ctx, rctx, res, context)
	case plugin.RawAction:
		return HandleSuccessRawResult(ctx, rctx, res, context)
	default:
		return HandleSuccessJsonResult(ctx, rctx, res, context)
	}
}

func HandleErrorResult(ctx *gin.Context, rctx *RouterContext, res *share.Result, context *plugin.Context) error {
	metaData := make(map[string]any)
	metaData[share.REQUEST_ID_KEY] = context.RequestID.String()
	for key, val := range context.ResponseMetadata {
		metaData[key] = handleValue(val, rctx)
	}
	for key, val := range res.Metadata {
		metaData[key] = handleValue(val, rctx)
	}
	metaData[share.RESPONSE_TIME_KEY] = time.Since(context.StartRequest).String()
	v, ok := <-res.Result
	if !ok {
		ctx.Data(context.ResponseCode, share.JSON_CONTENT_TYPE, jsonErrorResult(share.NewProcessError(500, "Unknown error"), context, metaData))
		return nil
	}
	share.ReadResult(res)
	switch val := v.(type) {
	case string:
		ctx.Data(context.ResponseCode, share.JSON_CONTENT_TYPE, jsonErrorResult(share.NewProcessError(500, val), context, metaData))
	case map[string]any:
		msg := "Unknown error"
		code := 500
		if obj, ok := val["err_text"]; ok {
			if m, ok := obj.(string); ok {
				msg = m
			}
		}
		if obj, ok := val["err_code"]; ok {
			if m, ok := obj.(int); ok {
				code = m
			}
		}
		ctx.Data(context.ResponseCode, share.JSON_CONTENT_TYPE, jsonErrorResult(share.NewProcessError(code, msg), context, metaData))
	case error:
		ctx.Data(context.ResponseCode, share.JSON_CONTENT_TYPE, jsonErrorResult(val, context, metaData))
	case *error:
		ctx.Data(context.ResponseCode, share.JSON_CONTENT_TYPE, jsonErrorResult(*val, context, metaData))
	default:
		ctx.Data(context.ResponseCode, share.JSON_CONTENT_TYPE, jsonErrorResult(share.NewProcessError(500, "Unknown error"), context, metaData))
	}

	return nil
}
