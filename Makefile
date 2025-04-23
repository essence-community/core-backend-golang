include .env

PROJECTNAME=ungate

# Go related variables.
GOBASE=$(shell pwd)
GOPATHSERVER=$(GOBASE)/ungate
GOPATHPLUGINS=$(GOBASE)/plugins
GOBIN=$(GOBASE)/bin
GOPLUGIN=$(GOBASE)/bin/plugin
GOFILES=$(shell cd ungate; ls *.go)

# Redirect error output to a file, so we can show it in development mode.
STDERR=$(GOBASE)/logs/.$(PROJECTNAME)-stderr.txt

# PID file will keep the process id of the server
PID=/tmp/.$(PROJECTNAME).pid

# Make is verbose in Linux. Make it silent.
MAKEFLAGS += --silent

## install: Install missing dependencies. Runs `go get` internally. e.g; make install get=github.com/foo/bar
#install: go-get

## start: Start in development mode. Auto-starts when code changes.
#start:
#    bash -c "trap 'make stop' EXIT; $(MAKE) compile start-server watch run='make compile start-server'"

## stop: Stop development mode.
stop: stop-server

start-server: stop-server
	@echo "  >  $(PROJECTNAME) is available at $(ADDR)"
	@-$(GOBIN)/$(PROJECTNAME) 2>&1 & echo $$! > $(PID)
	@cat $(PID) | sed "/^/s/^/  \>  PID: /"

stop-server:
	@-touch $(PID)
	@-kill `cat $(PID)` 2> /dev/null || true
	@-rm $(PID)

## watch: Run given command when code changes. e.g; make watch run="echo 'hey'"
watch:
	@GOPATH=$(GOPATH) GOBIN=$(GOBIN) yolo -i . -e vendor -e bin -c "$(run)"

restart-server: stop-server start-server

## compile: Compile the binary.
compile:
	@-mkdir -p $(GOBASE)/logs
	@-touch $(STDERR)
	@-rm $(STDERR)
	@-$(MAKE) -s go-compile 2> $(STDERR)
	@cat $(STDERR) | sed -e '1s/.*/\nError:\n/'  | sed 's/make\[.*/ /' | sed "/^/s/^/     /" 1>&2

## exec: Run given command, wrapped with custom GOPATH. e.g; make exec run="go test ./..."
exec:
	@GOPATH=$(GOPATH) GOBIN=$(GOBIN) $(run)

## clean: Clean build files. Runs `go clean` internally.
clean:
	@(MAKEFILE) go-clean

go-compile: go-clean go-get go-build

go-build:
	@echo "  >  Building binary..."
	@cd $(GOPATHSERVER); GOBIN=$(GOBIN) go generate
	@cd $(GOPATHSERVER); GOBIN=$(GOBIN) go build -gcflags="all=-N -l" -o $(GOBIN)/$(PROJECTNAME) $(GOFILES)
	@for path in $(shell ls $(GOPATHPLUGINS)) ; do \
        cd $(GOPATHPLUGINS)/$$path; GOBIN=$(GOPLUGIN) go build -buildmode=plugin -gcflags="all=-N -l" -o $(GOPLUGIN)/$$path.so $(ls *.go); \
    done

go-get:
	@echo "  >  Checking if there is any missing dependencies..."
	@cd $(GOPATHSERVER); GOBIN=$(GOBIN) go get

go-clean:
	@echo "  >  Cleaning build cache"
	@rm -rf $(GOBIN); rm -rf $(GOBASE)/vendor; rm -rf $(GOBASE)/pkg
	@cd $(GOPATHSERVER); GOBIN=$(GOBIN) go clean

.PHONY: help
all: help
help: Makefile
	@echo
	@echo " Choose a command run in "$(PROJECTNAME)":"
	@echo
	@sed -n 's/^##//p' $< | column -t -s ':' |  sed -e 's/^/ /'
	@echo