package error_gate

import "share"

var (
	/** Сигнал о прекращении дальнейшей обработки : (никуда не выводится) */
	ABORT_PROCESSING_ERROR = share.NewProcessError(0, "")
	/** Ошибка: отсутствует обязательный параметр */
	REQUIRED_PARAM = share.NewProcessError(
		101,
		"Required jsonGate parameter not found or unsupported action or not found provider",
	)
	/** Ошибка: запрос должен выполняться через метод POST */
	REQUIRED_POST = share.NewProcessError(
		102,
		"Specified action requires POST request",
	)
	/** Ошибка: запрос не реализован */
	NOT_IMPLEMENTED = share.NewProcessError(103, "Specified action not implemented")
	/** Ошибка: вызываемый запрос не найден в БД */
	NOTFOUND_QUERY = share.NewProcessError(104, "Specified query not found")
	/** Ошибка: не поддерживаемого метода http */
	UNSUPPORTED_METHOD = share.NewProcessError(105, "Unsupported method")
	/** Ошибка: не поддерживаемого метода http */
	UNSUPPORTED_CONTENT_TYPE = share.NewProcessError(106, "Unsupported Content-Type")
	/** Ошибка: запрос требует аутентификации, не указана или указана устаревшая сессия */
	REQUIRED_AUTH = share.NewProcessError(
		201,
		"Session not found, specified query requires authentication",
	)
	/** Ошибка: для данного запроса обязательно указание схемы */
	REQUIRED_SCHEMA = share.NewProcessError(
		105,
		"Schema parameter not found, specified query requires schema",
	)
	/** Ошибка: не удалось сменить схему на указанную */
	FAILED_ALTER_SCHEMA = share.NewProcessError(
		202,
		"Schema alteration failed, query execution not performed",
	)
	/** Ошибка: схема не существует */
	INVALID_SCHEMA = share.NewProcessError(207, "Specified schema does not exists")
	/** Ошибка: не удалось авторизоваться */
	AUTH_UNAUTHORIZED = share.NewProcessError(401, "Unauthorized")
	/** Ошибка: не доступа*/
	AUTH_DENIED      = share.NewProcessError(203, "Access denied")
	AUTH_CALL_REMOTE = share.NewProcessError(208, "Error call remote service")
	/** Ошибка: не удалось инициализировать сессию */
	AUTH_SESSION = share.NewProcessError(204, "Session initialization error")
	/** Ошибка: запрос плагина вернул некорректные данные */
	INVALID_PLUGIN_RESULT = share.NewProcessError(
		205,
		"Unexpected result of plugin call, no output data found",
	)
	/** Ошибка: запрос файла вернул некорректные данные */
	INVALID_FILE_RESULT = share.NewProcessError(
		206,
		"Unexpected result of file select, no file info found",
	)
	/** Ошибка: файл слишком большой чтобы быть загруженным */
	FILE_ROW_SIZE = share.NewProcessError(
		110,
		"Unexpected result of file select, to many rows",
	)
	/** Ошибка: файл слишком большой чтобы быть загруженным */
	FILE_SIZE = share.NewProcessError(
		106,
		"Invalid length of file, can't download files over 2Gb",
	)
	/** Ошибка: для закачки файла требуется multipart запрос */
	UPLOAD_FORM_ENCTYPE = share.NewProcessError(
		107,
		"Form should be of enctype multipart/form-data for the file uploads",
	)
	/** Ошибка: закачка файла возможна только с запросами типа alter session */
	UPLOAD_NO_NEW_DBCONN = share.NewProcessError(
		108,
		"Upload can't be performed with such type of query : (kd_type != 1)",
	)
	/** Ошибка: произвольная ошибка плагина : compileErrorResult(может использоваться плагином) */
	PLUGIN_ERROR = share.NewProcessError(300, "Any plugin error")
	/** Ошибка: указанный плагин не найден : compileErrorResult(например, не указан в конфигурации) */
	PLUGIN_NOT_FOUND = share.NewProcessError(301, "Specified plugin not found")
	/** Ошибка: указанный плагин не найден : compileErrorResult(например, не указан в конфигурации) */
	JSON_PARSE = share.NewProcessError(400, "Not valid json")
	/** Ошибка: указанный плагин не найден : compileErrorResult(например, не указан в конфигурации) */
	MAINTENANCE_WORK = share.NewProcessError(
		401,
		"Now going maintenance work, please wait",
	)
)

func REDIRECT_MESSAGE(url string) share.ProcessError { return share.NewProcessError(302, url) }
