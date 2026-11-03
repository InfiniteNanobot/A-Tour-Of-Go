#!/bin/sh

set -- *_test.go
if [ ! -f "$1" ]; then
    echo "No *_test.go files found" >&2
    exit 1
fi

fail_flag=0

for s do
    echo "-- Testing ${s} --"

    if ! go test -v "$s" "${s%_test.go}.go"; then
        fail_flag=1
    fi
done

exit "$fail_flag"
