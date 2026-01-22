#!/bin/bash

set -euo pipefail

root="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )/../.."

cd "${root}"

echo
echo "==="
echo "=== go modules"
echo "==="
echo

while read -r file
do
  dir="$( dirname "${file}" )"

  echo
  echo "=== ${dir}"
  echo 

  pushd "${root}/${dir}" > /dev/null

  go mod tidy
  go fmt ./...
  go test -count 1 -race -shuffle=on ./...

  popd > /dev/null
done < <(
  find . -type f -name go.mod -not -path '*/tmp/*' | sort
)

echo
echo "==="
echo "=== go builds"
echo "==="
echo

while read -r file
do
  dir="$( dirname "${file}" )"

  echo
  echo "=== ${dir}"
  echo 

  pushd "${root}/${dir}" > /dev/null

  go build -o /dev/null .

  popd > /dev/null
done < <(
  find . -type f -name main.go -not -path '*/tmp/*' | sort
)

echo
echo "==="
echo "=== testsuites"
echo "==="
echo

rm -fr tmp/earl-reports
find . -type d -name testoutput -exec rm -fr {} +

while read -r dir
do
  echo
  echo "=== ${dir}"
  echo 

  pushd "${root}/${dir}" > /dev/null

  mkdir testoutput

  export TESTING_EARL_OUTPUT="testoutput/earl.ttl"
  export TESTING_DEV_EARL_SUMMARY_OUTPUT="testoutput/earl-summary.txt"

  go test -count 1 .

  popd > /dev/null
done < <(
  find . -type f -name testsuite_test.go -not -path '*/tmp/*' -exec dirname {} \; | sort
)

mkdir -p tmp/earl-reports

while read -r file
do
  testpackage="$( dirname "$(dirname "${file}")" )"
  dest="${root}/tmp/earl-reports/${testpackage}.ttl"

  mkdir -p "$( dirname "${dest}" )"
  cp "${file}" "${dest}"
done < <(
  find . -path '*/testoutput/earl.ttl' | sort
)

pushd tmp > /dev/null

find earl-reports -type f -print0 \
  | sort -z \
  | tar -czf earl-reports.tar.gz --null -T -

popd > /dev/null

echo
echo "==="
echo "=== jelly-cli validate"
echo "==="
echo

if ! which jelly-cli > /dev/null; then
  echo "SKIPPED: jelly-cli not found"
else
  testdata_dir="${root}/tmp/jelly-protobuf-test-testdata"

  rm -fr "${testdata_dir}"
  mkdir "${testdata_dir}"
  tar -xzf jelly/testsuites/jelly-protobuf-test/testdata.tar.gz -C "${testdata_dir}"

  TESTING_JELLY_CLI_VALIDATE_TESTDATA_DIR="${testdata_dir}" \
  go test -count 1 ./jelly/testsuites/jelly-protobuf-test
fi

echo
echo "==="
echo "=== git diff"
echo "==="
echo

git diff --exit-code
