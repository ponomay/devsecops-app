FROM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS builder

WORKDIR /src

COPY go.mod main.go ./

ARG VERSION=dev

RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-X main.version=${VERSION}" \
    -o /usr/local/bin/devsecops-app .

FROM scratch AS runtime

COPY --from=builder /usr/local/bin/devsecops-app /usr/local/bin/devsecops-app

USER 10001:10001

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/devsecops-app"]
