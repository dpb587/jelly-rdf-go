#!/bin/bash

set -euo pipefail

gitref=refs/tags/v1.1.3

cd "$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"

rm -fr jelly-protobuf

git clone --no-checkout https://github.com/Jelly-RDF/jelly-protobuf.git jelly-protobuf

cd jelly-protobuf

git reset "${gitref}"

git archive HEAD | tar -xzf- $( git ls-tree --name-only -r HEAD | grep \
  -e '^LICENSE' \
  -e '^proto/'
)

cat > .git.sh <<EOF
git init
git remote add origin $( git remote get-url origin )
git fetch origin
git reset $( git rev-parse HEAD )
EOF

HEAD_TIME=$( git log -1 --format=%ci HEAD )

rm -fr .git

gtar -cf- \
  --sort=name \
  --format=posix \
  --pax-option='exthdr.name=%d/PaxHeaders/%f' \
  --pax-option='delete=atime,delete=ctime' \
  --clamp-mtime \
  --mtime="${HEAD_TIME}" \
  --numeric-owner \
  --owner=0 \
  --group=0 \
  --mode='go+u,go-w' \
  . \
  | gzip \
    --no-name \
    --best \
    > ../jelly-protobuf.tar.gz

set -x
sed -i '' -E 's#(<!--PBREF-->).+(<!--/PBREF-->)#\1'"${gitref#refs/tags/}"'\2#g' ../../../README.md
