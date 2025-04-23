package share

import "time"

const (
	PLUGIN_PARAM                    = "plugin"
	ACTION_PARAM                    = "action"
	QUERYNAME_PARAM                 = "query"
	SESSION_PARAM                   = "session"
	PROVIDER_PARAM                  = "provider"
	JSON_PARAM                      = "json"
	XML_PARAM                       = "xml"
	RAW_PARAM                       = "raw"
	REQUEST_ID_KEY                  = "requestId"
	RESPONSE_TIME_KEY               = "responseTime"
	TOTAL_KEY                       = "total"
	REQUEST_REMOTE_ADDR_PARAM       = "request_remote_addr"
	REQUEST_HOST_ADDR_PARAM         = "request_host_addr"
	SESSION_PARAM_PREFIX            = "sess_"
	SESSION_PARAM_PRIVATE_PREFIX    = "psess_"
	HEADER_PARAM_PREFIX             = "request_header_"
	OUT_PARAM_PREFIX                = "out_"
	FILE_NAME_COLUMN                = "filename"
	FILE_MIME_COLUMN                = "filetype"
	FILE_DATA_COLUMN                = "filedata"
	FILE_DEFAULT_NAME               = "example.txt"
	UPLOAD_FILE_NAME_SUFFIX         = "_name"
	UPLOAD_FILE_MIMETYPE_SUFFIX     = "_type"
	UPLOAD_FILE_SIZE_SUFFIX         = "_size"
	ERROR_FILE_NAME                 = "error.txt"
	ERROR_FILE_MIME                 = "text/plain"
	QUERY_GETSESSIONDATA            = "getsessiondata"
	QUERY_LOGOUT                    = "logout"
	JSON_CONTENT_TYPE               = "application/json; charset=utf-8"
	XML_CONTENT_TYPE                = "application/xml; charset=utf-8"
	FILE_CONTENT_TYPE               = "application/octet-stream"
	JSON_DATE_FORMAT_DEFAULT        = "2006-01-02T15:04:05"
	HEADER_NAME_CONTENT_TYPE        = "Content-Type"
	HEADER_NAME_CONTENT_DISPOSITION = "Content-Disposition"
	HEADER_NAME_CONTENT_LENGTH      = "Content-Length"
	HEADER_NAME_COOKIE              = "Cookie"
	HEADER_NAME_SET_COOKIE          = "Set-Cookie"
)

var (
	DATE_PARAM_PREFIX = []string{"DT_", "CD_", "CT_"}
	HIDDEN_PARAM      = []string{"cv_password", "token", "pwd", "password"}
	TIMEZONE_LOCATION = time.Local
)
