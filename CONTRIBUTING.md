# Contributing

Use Go 1.26. From a clone, run:

```sh
go test ./...
printf '8 / 3\nexit\n' | go run .
```

`calculator.go` implements the CLI and `calculator_test.go` checks its behavior. They sit beside the Dockerfile in this small project. If you change the container, report how you built and ran the image separately; the Go tests do not do that.

Fork the repo if needed, use a branch from `main`, and write a short commit subject describing the change. Add a failing regression test for a bug fix. The maintainer checks test output and end-user behavior before merging. Wait for `go-tests` on the pull request. There is no published review turnaround.
