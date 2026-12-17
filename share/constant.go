// Package share содержит константы, используемые в системе управления конфигурацией
// и обработки HTTP запросов.
package share

import "time"

// Константы для параметров запросов и ответов
const (
	// PLUGIN_PARAM - параметр для указания плагина в запросе
	PLUGIN_PARAM = "plugin"

	// ACTION_PARAM - параметр для указания действия в запросе
	ACTION_PARAM = "action"

	// QUERYNAME_PARAM - параметр для указания имени запроса
	QUERYNAME_PARAM = "query"

	// SESSION_PARAM - параметр для работы с сессиями
	SESSION_PARAM = "session"

	// PROVIDER_PARAM - параметр для указания провайдера
	PROVIDER_PARAM = "provider"

	// JSON_PARAM - параметр для JSON данных
	JSON_PARAM = "json"

	// XML_PARAM - параметр для XML данных
	XML_PARAM = "xml"

	// RAW_PARAM - параметр для сырых данных
	RAW_PARAM = "raw"

	// REQUEST_ID_KEY - ключ для идентификатора запроса
	REQUEST_ID_KEY = "requestId"

	// RESPONSE_TIME_KEY - ключ для времени ответа
	RESPONSE_TIME_KEY = "responseTime"

	// TOTAL_KEY - ключ для общего количества
	TOTAL_KEY = "total"

	// REQUEST_REMOTE_ADDR_PARAM - параметр для IP адреса клиента
	REQUEST_REMOTE_ADDR_PARAM = "request_remote_addr"

	// REQUEST_HOST_ADDR_PARAM - параметр для адреса хоста
	REQUEST_HOST_ADDR_PARAM = "request_host_addr"

	// SESSION_PARAM_PREFIX - префикс для параметров сессии
	SESSION_PARAM_PREFIX = "sess_"

	// SESSION_PARAM_PRIVATE_PREFIX - префикс для приватных параметров сессии
	SESSION_PARAM_PRIVATE_PREFIX = "psess_"

	// HEADER_PARAM_PREFIX - префикс для заголовков HTTP запроса
	HEADER_PARAM_PREFIX = "request_header_"

	// OUT_PARAM_PREFIX - префикс для выходных параметров
	OUT_PARAM_PREFIX = "out_"

	// Константы для работы с файлами
	FILE_NAME_COLUMN  = "filename"    // Колонка для имени файла
	FILE_MIME_COLUMN  = "filetype"    // Колонка для MIME типа файла
	FILE_DATA_COLUMN  = "filedata"    // Колонка для данных файла
	FILE_DEFAULT_NAME = "example.txt" // Имя файла по умолчанию

	// Суффиксы для загружаемых файлов
	UPLOAD_FILE_NAME_SUFFIX     = "_name" // Суффикс для имени загружаемого файла
	UPLOAD_FILE_MIMETYPE_SUFFIX = "_type" // Суффикс для MIME типа загружаемого файла
	UPLOAD_FILE_SIZE_SUFFIX     = "_size" // Суффикс для размера загружаемого файла

	// Константы для файлов ошибок
	ERROR_FILE_NAME = "error.txt"  // Имя файла ошибки
	ERROR_FILE_MIME = "text/plain" // MIME тип файла ошибки

	// Константы для запросов сессии
	QUERY_GETSESSIONDATA = "getsessiondata" // Запрос для получения данных сессии
	QUERY_LOGOUT         = "logout"         // Запрос для выхода из системы

	// MIME типы контента
	JSON_CONTENT_TYPE = "application/json; charset=utf-8" // MIME тип для JSON
	XML_CONTENT_TYPE  = "application/xml; charset=utf-8"  // MIME тип для XML
	FILE_CONTENT_TYPE = "application/octet-stream"        // MIME тип для файлов

	// Формат даты по умолчанию для JSON
	JSON_DATE_FORMAT_DEFAULT = "2006-01-02T15:04:05"

	// HTTP заголовки
	HEADER_NAME_CONTENT_TYPE        = "Content-Type"        // Заголовок типа контента
	HEADER_NAME_CONTENT_DISPOSITION = "Content-Disposition" // Заголовок disposition
	HEADER_NAME_CONTENT_LENGTH      = "Content-Length"      // Заголовок длины контента
	HEADER_NAME_COOKIE              = "Cookie"              // Заголовок cookie
	HEADER_NAME_SET_COOKIE          = "Set-Cookie"          // Заголовок установки cookie
)

// Переменные для работы с параметрами и настройками
var (
	// DATE_PARAM_PREFIX - префиксы для параметров даты
	// Используются для автоматического парсинга дат в различных форматах
	DATE_PARAM_PREFIX = []string{"DT_", "CD_", "CT_"}

	// HIDDEN_PARAM - список параметров, которые должны быть скрыты в логах
	// Содержит чувствительные данные, такие как пароли и токены
	HIDDEN_PARAM = []string{"cv_password", "token", "pwd", "password"}

	// TIMEZONE_LOCATION - временная зона по умолчанию для приложения
	// Используется для парсинга и форматирования дат
	TIMEZONE_LOCATION = time.Local
)
