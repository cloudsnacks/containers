FROM --platform=$BUILDPLATFORM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build

ARG TARGETARCH

WORKDIR /src
COPY go.mod main.go main_test.go ./
RUN go vet ./... \
    && go test ./... \
    && CGO_ENABLED=0 GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/file-credential-provider .

FROM alpine:3.24@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b

RUN addgroup -g 1001 provider \
    && adduser -u 1001 -G provider -D -H -s /sbin/nologin provider

COPY --from=build /out/file-credential-provider /usr/local/bin/file-credential-provider

USER provider

ENTRYPOINT ["/usr/local/bin/file-credential-provider"]

LABEL org.opencontainers.image.description="Kubelet image credential provider that answers with a username and password read from files"
