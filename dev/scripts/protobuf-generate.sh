#!/bin/bash

set -eou pipefail

datapact_dir="$( cd "$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )/../../.." ; pwd )"

module="$( grep ^module go.mod | awk '{ print $2 }')"

export PROTOTMP="${datapact_dir}/tmp/protobuf"
export PATH="${PROTOTMP}/bin:${PATH}"

if ! [ -e "${PROTOTMP}/bin/protoc" ]
then
  mkdir -p "${PROTOTMP}"
  pushd "${PROTOTMP}"
  
  if [[ "$OSTYPE" == "darwin"* ]]; then
    if [[ $(uname -m) == "arm64" ]]; then
      PROTOC_ARCH="osx-aarch_64"
    else
      PROTOC_ARCH="osx-x86_64"
    fi
  else
    PROTOC_ARCH="linux-x86_64"
  fi
  
  curl -Lo archive.zip https://github.com/protocolbuffers/protobuf/releases/download/v25.3/protoc-25.3-${PROTOC_ARCH}.zip
  unzip archive.zip
  rm archive.zip
  popd
fi

for cmd in \
  google.golang.org/protobuf/cmd/protoc-gen-go \
  google.golang.org/grpc/cmd/protoc-gen-go-grpc
do
  GOBIN="${PROTOTMP}/bin" go install "${cmd}"
done

#
# ready
#

if [[ "${1:-}" == "reset" ]]
then
  find ./ \
    \( -name '*.pb.go' \) \
    -a -not -path '*/vendor/*' \
    -delete

  rm -fr internal/upstream/jelly-protobuf
fi

if ! [ -e internal/upstream/jelly-protobuf ]
then
  mkdir -p internal/upstream/jelly-protobuf
  tar -xzf internal/upstream/jelly-protobuf.tar.gz -C internal/upstream/jelly-protobuf
fi

protoc \
  -I ./internal/upstream/jelly-protobuf/proto \
  --go_out ./ \
    --go_opt module="${module}" \
    --go_opt Mrdf.proto="${module}/jellypb" \
    --go_opt Mgrpc.proto="${module}/jellypb" \
    --go_opt Mpatch.proto="${module}/jellypb" \
  --go-grpc_out ./ \
    --go-grpc_opt module="${module}" \
    --go-grpc_opt Mrdf.proto="${module}/jellypb" \
    --go-grpc_opt Mgrpc.proto="${module}/jellypb" \
    --go-grpc_opt Mpatch.proto="${module}/jellypb" \
  ./internal/upstream/jelly-protobuf/proto/*.proto
