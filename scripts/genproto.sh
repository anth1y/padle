#!/bin/bash
#
# Generate all flock protobuf bindings.
# Run from repository root.
#
set -e

if ! [[ "$0" =~ "scripts/genproto.sh" ]]; then
	echo "must be run from repository root"
	exit 255
fi

# for now, be conservative about what version of protoc we expect
if ! [[ $(protoc --version) =~ "3.0.0" ]]; then
	echo "could not find protoc 3.0.0, is it installed + in PATH?"
	exit 255
fi

# directories containing protos to be built
DIRS="./protobuf"


# set up self-contained GOPATH for building
export GOPATH=${PWD}/gopath
export GOBIN=${PWD}/bin
export PATH="${GOBIN}:${PATH}"

PROJ_ROOT="${GOPATH}/src/github.com/RocketryLabs"
FLOCK_ROOT="${PROJ_ROOT}/flock"
GOGOPROTO_ROOT="${GOPATH}/src/github.com/gogo/protobuf"
GOGOPROTO_PATH="${GOGOPROTO_ROOT}:${GOGOPROTO_ROOT}/protobuf"

rm -f "${FLOCK_ROOT}"
mkdir -p "${OS_ROOT}"
ln -s "${PWD}" "${FLOCK_ROOT}"

# Ensure we have the right version of protoc-gen-gogo by building it every time.
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install golang.org/x/tools/cmd/goimports@latest
pushd "${GOGOPROTO_ROOT}"
	git reset --hard "${GOGO_PROTO_SHA}"
	make install
popd

for dir in ${DIRS}; do
	[ ! -d "${dir}" ] && continue
	pushd ${dir}
		protoc --gogofast_out=plugins=grpc,import_prefix=github.com/RocketryLabs/:. --proto_path=.:"${GOGOPROTO_PATH}":"${COREOS_ROOT}":${GOPATH}/src *.proto
		sed -i.bak -E "s/github\.com\/RocketryLabs\/(gogoproto|github\.com|golang\.org|google\.golang\.org)/\1/g" *.pb.go
		sed -i.bak -E 's/github\.com\/RocketryLabs\/(errors|fmt|io)/\1/g' *.pb.go
		sed -i.bak -E 's/import fmt \"fmt\"//g' *.pb.go
		rm -f *.bak
		goimports -w *.pb.go
	popd
done
