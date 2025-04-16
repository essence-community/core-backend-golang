package main

import (
	"flag"
	"fmt"
	"os"
	"share"
	"strings"

	_ "embed" // for embedding the YAML file
)

var (
	cmdIsVersion  bool
	cmdIsHelp     bool
	cmdIsDebug    bool
	cmdConfigFile string

	//go:embed resource/application.yaml
	defaultConfig string
)

func init_config() {
	conf := share.GetConfig()
	conf.LoadYamlString(defaultConfig)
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
}
