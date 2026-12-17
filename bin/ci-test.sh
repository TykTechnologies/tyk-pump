#!/bin/bash

set -e

export GO111MODULE=on

# print a command and execute it
show() {
 echo "$@" >&2
 eval "$@"
}

fatal() {
 echo "$@" >&2
 exit 1
}

TEST_TIMEOUT=20m

show go vet . || fatal "go vet errored"

GO_FILES=$(find * -name '*.go' -not -path 'vendor/*' -not -name 'bindata.go')

echo "Formatting checks..."

FMT_FILES="$(gofmt -s -l ${GO_FILES})"
if [[ -n ${FMT_FILES} ]]; then
    fatal "Run 'gofmt -s -w' on these files:\n$FMT_FILES"
fi

echo "gofmt check is ok!"

IMP_FILES="$(go run golang.org/x/tools/cmd/goimports@v0.33.0 -l ${GO_FILES})"
if [[ -n ${IMP_FILES} ]]; then
    fatal "Run 'go run golang.org/x/tools/cmd/goimports@v0.33.0 -w' on these files:\n$IMP_FILES"
fi

echo "goimports check is ok!"

PKGS=$(go list github.com/TykTechnologies/tyk-pump/...)
# pumps runs without the race detector (see the loop below).
NORACE_PKGS=$(echo "${PKGS}" | grep 'pumps$' || true)
RACE_PKGS=$(echo "${PKGS}" | grep -v 'pumps$' || true)

# Compile every test binary with all CPUs before the serial loop below,
# without running any test (-exec=true runs /bin/true instead of the binary).
# The loop then finds compiled packages in the build cache and only links.
# Each call must use the same build flags as its pass in the loop (-race,
# -tags, GOEXPERIMENT, and -cover, which --coverprofile implies), or the cache
# misses. A failure only warns; the loop reports it per package.
compile() {
    go test -exec=true -count=1 "$@" > /dev/null || echo "::warning::test compile pre-pass failed; the test run reports the errors"
}
echo "Compiling test binaries..."
compile -race -cover ${RACE_PKGS}
compile -cover ${NORACE_PKGS}
GOEXPERIMENT=boringcrypto compile -tags=boringcrypto -race -cover ${RACE_PKGS}
GOEXPERIMENT=boringcrypto compile -tags=boringcrypto -cover ${NORACE_PKGS}

for pkg in ${PKGS};
do
    race="-race"
    echo "Testing... $pkg"
    if [[ ${pkg} == *"pumps" ]]; then
        # run pumps tests without race detector until we add correct testing
        race=""
        # run tests twice for tyk-pump/pumps with different MONGO_DRIVER values
        MONGO_DRIVERS=("mgo" "mongo-go")
        for mongo_driver in "${MONGO_DRIVERS[@]}"; do
            echo "Running tests with MONGO_DRIVER=$mongo_driver"
            export MONGO_DRIVER=$mongo_driver
            coveragefile=`echo "$pkg" | awk -F/ '{print $NF}'`
            show go test -count=1 -timeout ${TEST_TIMEOUT} ${race} --coverprofile=${coveragefile}.cov -v ${pkg}
        done
    else
        coveragefile=`echo "$pkg" | awk -F/ '{print $NF}'`
        show go test -count=1 -timeout ${TEST_TIMEOUT} ${race} --coverprofile=${coveragefile}.cov -v ${pkg}
    fi
    echo "Running tests with GOEXPERIMENT=boringcrypto"
    # Set per command, so the next package's normal pass runs without it.
    show GOEXPERIMENT=boringcrypto go test -count=1 -tags=boringcrypto -timeout ${TEST_TIMEOUT} ${race} --coverprofile=${coveragefile}-boringcrypto.cov -v ${pkg}
done