# Go multi-stage container example

A standalone example for Go developers learning multi-stage Docker builds. It builds `line-tally`, a small program that reports the number of input lines and the number that contain non-whitespace text.

## Run it with Go

Use Go 1.26. From a clone:

```sh
printf 'sun\n\nmoon\n' | go run ./cmd/line-tally
```

Expected output: `lines=3 nonblank=2`. The program reads standard input until EOF.

## Build and run the image

```sh
docker build -t line-tally .
printf 'sun\n\nmoon\n' | docker run --rm -i line-tally
```

The first stage compiles a static binary. The final `scratch` image contains only that binary and runs as numeric user `65532`. The workflow tests the Go program and separately checks the container output.

The two-stage build is based on a pattern learned from [Abhishek Veeramalla's Go multi-stage Docker lesson](https://github.com/iam-veeramalla/Docker-Zero-to-Hero/blob/main/examples/golang-multi-stage-docker-build/Dockerfile). The program and Dockerfile in this version are separate implementations. This repository does not grant a license for the tutorial's files or for earlier revisions that contained them.

See [CONTRIBUTING.md](CONTRIBUTING.md) for review steps and [CHANGELOG.md](CHANGELOG.md) for unreleased changes.
