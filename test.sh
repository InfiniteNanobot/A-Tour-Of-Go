#!/bin/sh

fail_flag=0

for s in `ls *_test.go`
do
    echo "-- Testing ${s} --"

    # Execute go test
    go test -v "${s}" "${s%_test.go}.go"
    # Chech SUCCESS or FAIL
    if [ $? -ne 0 ]; then
        fail_flag=1
    fi
done

exit $fail_flag
