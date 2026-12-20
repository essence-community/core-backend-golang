package constant

import (
	_ "embed" // for embedding the YAML file
)

//go:generate sh -c "printf %s $(date +%Y-%m-%dT%H:%M:%S) > DATE_BUILD"
//go:generate sh -c "printf '0.0.1_%s' $(git rev-parse --short=8 HEAD) > VERSION"

var (
	AppName string = "Ungate"

	//go:embed DATE_BUILD
	DateBuild string

	//go:embed VERSION
	AppVersion string
)
