package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"share"
	"strings"
	"ungate/http"

	_ "embed" // for embedding the YAML file

	"github.com/phuslu/log"
)

var (
	cmdIsVersion  bool
	cmdIsHelp     bool
	cmdIsDebug    bool
	cmdConfigFile string

	//go:embed resource/application.yaml
	defaultConfig string
	AppName       string = "Ungate"

	//go:generate -command sh -c "printf %s $(date +%Y-%m-%dT%H:%M:%S) > DATE_BUILD"
	//go:embed DATE_BUILD
	DateBuild string

	//go:generate -command sh -c "printf '0.0.1_%s' $(git rev-parse --short=8 HEAD) > VERSION"
	//go:embed VERSION
	AppVersion string
)

func init_config() {
	conf := share.GetConfig()
	conf.Lock()
	defer conf.Unlock()
	conf.LoadYamlString(defaultConfig)
	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	exPath := filepath.Dir(ex)
	conf.Set("plugin.dir", exPath+"/plugin")
	conf.LoadEnv("UNGATE_")
	if paths := os.Getenv("UNGATE_CONFIG_PATH"); paths != "" {
		if strings.Contains(paths, ";") {
			for _, path := range strings.Split(paths, ";") {
				conf.LoadFile(path)
			}
		} else if strings.Contains(paths, ",") {
			for _, path := range strings.Split(paths, ",") {
				conf.LoadFile(path)
			}
		} else {
			conf.LoadFile(paths)
		}
	}
	if cmdConfigFile != "" {
		if strings.Contains(cmdConfigFile, ";") {
			for _, path := range strings.Split(cmdConfigFile, ";") {
				conf.LoadFile(path)
			}
		} else if strings.Contains(cmdConfigFile, ",") {
			for _, path := range strings.Split(cmdConfigFile, ",") {
				conf.LoadFile(path)
			}
		} else {
			conf.LoadFile(cmdConfigFile)
		}
	}
}

func main() {
	flag.BoolVar(&cmdIsVersion, "v", false, "show version")
	flag.BoolVar(&cmdIsVersion, "version", false, "show version")
	flag.BoolVar(&cmdIsHelp, "h", false, "show help")
	flag.BoolVar(&cmdIsHelp, "help", false, "show help")
	flag.BoolVar(&cmdIsDebug, "d", false, "debug mode")
	flag.BoolVar(&cmdIsDebug, "debug", false, "debug mode")
	flag.StringVar(&cmdConfigFile, "c", "", "config file")
	flag.StringVar(&cmdConfigFile, "config", "", "config file")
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
	flag.Parse()
	if cmdIsVersion {
		fmt.Printf("%v version: v%v\n", AppName, AppVersion)
		os.Exit(0)
	}
	if cmdIsHelp {
		flag.Usage()
		os.Exit(0)
	}
	init_config()
	share.InitLogger(AppName, AppVersion)
	if cmdIsDebug {
		log.DefaultLogger.SetLevel(log.DebugLevel)
	}
	err := http.Init()
	if err != nil {
		fmt.Print(err)
	}
}
