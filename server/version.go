package main

import _ "embed"

var (
	AppName   string = "Ungate"
	DateBuild        = "2023-10-01"
)

//go:generate sh -c "printf '0.0.1_%s' $(git rev-parse HEAD) > VERSION"
//go:embed VERSION
var AppVersion string
