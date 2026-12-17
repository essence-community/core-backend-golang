// Package main - точка входа в приложение Ungate
// Ungate - это HTTP сервер с поддержкой плагинов и модульной архитектуры
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"share"
	"strings"
	"ungate/constant"
	"ungate/http"

	_ "embed" // для встраивания YAML файла

	"go.uber.org/zap"
)

// Глобальные переменные для командной строки
var (
	cmdIsVersion  bool   // Флаг показа версии
	cmdIsHelp     bool   // Флаг показа справки
	cmdIsDebug    bool   // Флаг отладочного режима
	cmdConfigFile string // Путь к файлу конфигурации

	//go:embed resource/application.yaml
	defaultConfig string // Встроенная конфигурация по умолчанию
)

// init_config инициализирует конфигурацию приложения
//
// Особенности:
//   - Загружает встроенную конфигурацию по умолчанию
//   - Устанавливает путь к плагинам относительно исполняемого файла
//   - Загружает переменные окружения с префиксом UNGATE_
//   - Загружает дополнительные файлы конфигурации из переменной UNGATE_CONFIG_PATH
//   - Загружает файлы конфигурации из командной строки
//   - Устанавливает имя и версию приложения
func init_config() {
	conf := share.GetConfig()

	// Загрузка встроенной конфигурации по умолчанию
	conf.LoadYamlString(defaultConfig)

	// Определение пути к исполняемому файлу для установки пути к плагинам
	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	exPath := filepath.Dir(ex)
	conf.Set("plugin.dir", exPath+"/plugin")

	// Загрузка переменных окружения с префиксом UNGATE_
	conf.LoadEnv("UNGATE_")

	// Загрузка дополнительных файлов конфигурации из переменной окружения
	if paths := os.Getenv("UNGATE_CONFIG_PATH"); paths != "" {
		if strings.Contains(paths, ";") {
			// Разделитель - точка с запятой (Windows)
			for _, path := range strings.Split(paths, ";") {
				conf.LoadFile(path)
			}
		} else if strings.Contains(paths, ",") {
			// Разделитель - запятая (Unix)
			for _, path := range strings.Split(paths, ",") {
				conf.LoadFile(path)
			}
		} else {
			// Один файл
			conf.LoadFile(paths)
		}
	}

	// Загрузка файлов конфигурации из командной строки
	if cmdConfigFile != "" {
		if strings.Contains(cmdConfigFile, ";") {
			// Разделитель - точка с запятой (Windows)
			for _, path := range strings.Split(cmdConfigFile, ";") {
				conf.LoadFile(path)
			}
		} else if strings.Contains(cmdConfigFile, ",") {
			// Разделитель - запятая (Unix)
			for _, path := range strings.Split(cmdConfigFile, ",") {
				conf.LoadFile(path)
			}
		} else {
			// Один файл
			conf.LoadFile(cmdConfigFile)
		}
	}

	// Установка имени и версии приложения в конфигурацию
	conf.Set("server.AppName", constant.AppName)
	conf.Set("server.AppVersion", constant.AppVersion)
}

// main - основная функция приложения
//
// Поддерживаемые флаги командной строки:
//
//	-v, --version   показать версию приложения
//	-d, --debug     включить отладочный режим
//	-h, --help      показать справку
//	-c, --config    указать файл конфигурации
//
// Примеры использования:
//
//	ungate -v                    # Показать версию
//	ungate -d                    # Запустить в отладочном режиме
//	ungate -c config.yaml        # Использовать файл конфигурации
//	ungate -c "cfg1.yaml,cfg2.yaml"  # Использовать несколько файлов
func main() {
	// Определение флагов командной строки
	flag.BoolVar(&cmdIsVersion, "v", false, "show version")
	flag.BoolVar(&cmdIsVersion, "version", false, "show version")
	flag.BoolVar(&cmdIsHelp, "h", false, "show help")
	flag.BoolVar(&cmdIsHelp, "help", false, "show help")
	flag.BoolVar(&cmdIsDebug, "d", false, "debug mode")
	flag.BoolVar(&cmdIsDebug, "debug", false, "debug mode")
	flag.StringVar(&cmdConfigFile, "c", "", "config file")
	flag.StringVar(&cmdConfigFile, "config", "", "config file")

	// Настройка функции справки
	flag.Usage = func() {
		fmt.Print(`Usage:
  ungate [options]
Options:
  -v, --version   show version
  -d, --debug     debug mode
  -h, --help      show help
  -c, --config    config file
`)
	}

	// Парсинг аргументов командной строки
	flag.Parse()

	// Обработка флага версии
	if cmdIsVersion {
		fmt.Printf("%v version: v%v\n", constant.AppName, constant.AppVersion)
		os.Exit(0)
	}

	// Обработка флага справки
	if cmdIsHelp {
		flag.Usage()
		os.Exit(0)
	}

	// Инициализация конфигурации
	init_config()

	// Инициализация логгера с именем и версией приложения
	share.InitLogger(constant.AppName, constant.AppVersion)

	// Установка уровня логирования в отладочном режиме
	if cmdIsDebug {
		share.SetLogLevel("debug")
	}

	// Инициализация и запуск HTTP сервера
	err := http.Init()
	if err != nil {
		zap.L().Error("start server", zap.Error(err))
	}
}
