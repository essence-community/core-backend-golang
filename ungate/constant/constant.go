package constant

import (
	_ "embed" // for embedding the YAML file
)

var (
	AppName string = "Ungate"

	//go:generate -command sh -c "printf %s $(date +%Y-%m-%dT%H:%M:%S) > DATE_BUILD"
	//go:embed DATE_BUILD
	DateBuild string

	//go:generate -command sh -c "printf '0.0.1_%s' $(git rev-parse --short=8 HEAD) > VERSION"
	//go:embed VERSION
	AppVersion string
)
