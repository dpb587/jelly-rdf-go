#!/bin/bash

set -euo pipefail

cd "$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )/../../examples"

go mod tidy

go run ./encode-decode \
  > encode-decode/readme-output.txt

cd ../cmd/jelly-rdf

go run . --help \
  > ../../dev/artifacts/readme-jelly-rdf-help.txt
