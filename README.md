# Go calculator container example

A small terminal calculator for people learning how to run a Go program and package it in a container. It adds, subtracts, multiplies and divides integers. Division truncates toward zero.

## Run it locally

Use Go 1.26. From a clone:

```sh
go run .
```

Type `8 / 3` and press Enter. The program prints `Result: 2`. Type `exit` or close standard input to quit. You can also run a repeatable example directly:

```sh
printf '8 / 3\nexit\n' | go run .
```

## Container recipe

Despite the repository name, the checked-in [Dockerfile](Dockerfile) is single-stage. The `build` label names its only stage; there is no separate runtime stage. CI currently verifies the Go program, not the image.

## Contribute

Run `go test ./...`. See [CONTRIBUTING.md](CONTRIBUTING.md) for where the tests live and [CHANGELOG.md](CHANGELOG.md) for unreleased changes.
