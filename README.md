# A Tour of Go

This repository contains the sample code and exercises from [A Tour of Go](https://go.dev/tour/), together with tests for the examples.

## Requirements

- Go 1.23.2 or later (the module declares Go 1.23.2)
- Docker, if you want to run the tests in the provided Go 1.24.2 container instead

## Run the tests

To run the tests locally:

```sh
make test
```

This runs each test file together with its corresponding example file. You can also run the test script directly with `bash test.sh`.

To run the tests in Docker, run:

```sh
bash run.sh
```

The Docker script uses the `golang:1.24.2-bookworm` image and requires Docker to be installed and running.
