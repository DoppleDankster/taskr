
BUILD_DIR ?= bin
PKG       := github.com/doppledankster/taskr/internal/version
TAG       := $(shell git describe --tag --always)
HASH      := $(shell git rev-parse --short HEAD)
USER      := $(shell whoami)
DATE      := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X '$(PKG).GitHash=$(HASH)' \
           -X '$(PKG).GitTag=$(TAG)' \
           -X '$(PKG).User=$(USER)' \
           -X '$(PKG).Date=$(DATE)' \

.PHONY: build
build:
	@echo "building bin/taskr ($(TAG))"
	@go build -ldflags "$(LDFLAGS)" -o ./bin/taskr ./cmd/taskr/*

