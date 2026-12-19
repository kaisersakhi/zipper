#!/bin/sh
set -e

# Migrate before serving, so a new version never runs against an old schema.
# Laravel holds a database lock while migrating, so this is safe with replicas.
./app migrate --force

exec ./app "$@"
