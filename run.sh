#!/bin/sh

IMAGE_NAME="golang:1.24.2-bookworm"
fail_flag=0

for s in `ls *_test.go`
do
    echo "-- ${s} --"
    if ! docker run --rm -v `pwd`:/root -w /root ${IMAGE_NAME} go test -v ${s} ${s%_test.go}.go; then
        fail_flag=1
    fi
done

exit $fail_flag
