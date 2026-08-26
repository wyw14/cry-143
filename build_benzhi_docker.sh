#!/bin/sh
set -eu
go build -mod=vendor -o pigflow ./cmd/pigflow
