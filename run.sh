#!/bin/sh

IMAGE_NAME="golang:1.24.2-bookworm"
for s in `ls *_test.go`
do
    echo "-- ${s} --"
    docker run --rm -v `pwd`:/root -w /root ${IMAGE_NAME} go test -v ${s} ${s%_test.go}.go
done
