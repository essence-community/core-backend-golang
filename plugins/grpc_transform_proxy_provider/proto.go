package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	pkgRe = regexp.MustCompile(`package\s+([A-Za-z0-9_.]+)\s*;`)
	svcRe = regexp.MustCompile(`(?s)service\s+([A-Za-z0-9_]+)\s*\{([^}]*)\}`)
	rpcRe = regexp.MustCompile(`rpc\s+([A-Za-z0-9_]+)\s*\(`)
)

func loadProto(spec string) (string, error) {
	if spec == "" {
		return "", fmt.Errorf("proto is required")
	}
	raw, err := os.ReadFile(spec)
	if err == nil {
		return string(raw), nil
	}
	if strings.Contains(spec, "service") {
		return spec, nil
	}
	return "", err
}

func parseProto(src string) (string, map[string][]string, error) {
	pkg := ""
	if m := pkgRe.FindStringSubmatch(src); m != nil {
		pkg = m[1]
	}
	found := svcRe.FindAllStringSubmatch(src, -1)
	if len(found) == 0 {
		return "", nil, fmt.Errorf("no service")
	}
	services := map[string][]string{}
	for _, m := range found {
		var rpcs []string
		for _, rpc := range rpcRe.FindAllStringSubmatch(m[2], -1) {
			rpcs = append(rpcs, rpc[1])
		}
		services[m[1]] = rpcs
	}
	return pkg, services, nil
}
