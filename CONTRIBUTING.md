# Contributing

Use Go 1.26. The command and its tests are in `cmd/line-tally/`; the two-stage Dockerfile is at the root. Start here:

```sh
go test ./...
printf 'sun\n\nmoon\n' | go run ./cmd/line-tally
```

If you touch the Dockerfile, build and run the image using the commands in [the README](README.md#build-and-run-the-image) and record the output. Do not copy tutorial code without a license that permits redistribution.

Fork the repo if needed, branch from `main`, and write a short commit subject that describes the change. Bug fixes should include regression tests. The maintainer checks the test and container results before merging. Wait for the `go-tests` and `image-smoke` jobs. There is no published review turnaround.
