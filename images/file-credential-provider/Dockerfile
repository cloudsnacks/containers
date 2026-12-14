FROM --platform=$BUILDPLATFORM golang:1.26-alpine@sha256:0178a641fbb4858c5f1b48e34bdaabe0350a330a1b1149aabd498d0699ff5fb2 AS build

ARG TARGETARCH

WORKDIR /src
COPY go.mod main.go main_test.go ./
RUN go vet ./... \
    && go test ./... \
    && CGO_ENABLED=0 GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/file-credential-provider .

FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

RUN addgroup -g 1001 provider \
    && adduser -u 1001 -G provider -D -H -s /sbin/nologin provider

COPY --from=build /out/file-credential-provider /usr/local/bin/file-credential-provider

USER provider

ENTRYPOINT ["/usr/local/bin/file-credential-provider"]

LABEL org.opencontainers.image.description="Kubelet image credential provider that answers with a username and password read from files"
