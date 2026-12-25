#!/bin/bash

# Build the package, not main.go, so Go stamps the git version into nav.
go build -trimpath -o ~/.local/bin/nav ./cmd/nav
