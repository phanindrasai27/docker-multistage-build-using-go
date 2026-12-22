FROM golang:1.26.6-alpine@sha256:3889b425f035be855a72fb4755265311293b6d414521f0a519d819df32222d83 AS compile
WORKDIR /build
COPY go.mod ./
COPY cmd/line-tally ./cmd/line-tally
RUN CGO_ENABLED=0 go build -trimpath -o /out/line-tally ./cmd/line-tally

FROM scratch
COPY --from=compile /out/line-tally /line-tally
USER 65532:65532
ENTRYPOINT ["/line-tally"]
