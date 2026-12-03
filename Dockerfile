# Sinjal: one static binary in an empty image (decision P0-03, docs/16).
# No shell, no package manager, nothing to patch; the binary checks its
# own health. Build: docker build -t sinjal .
#
# The build stage runs on the build platform and cross-compiles for the
# target (CGO_ENABLED=0, pure-Go SQLite), so `docker buildx build
# --platform linux/amd64,linux/arm64` needs no emulation. A plain
# `docker build` fills TARGETOS/TARGETARCH with the host's values.

ARG GO_VERSION=1.27.4

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
# cmd/sinjal imports time/tzdata, so SINJAL_TIMEZONE works without zoneinfo.
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/sinjal ./cmd/sinjal \
 && mkdir -p /out/data

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/sinjal /sinjal
# A new named volume takes this directory's owner, so the non-root user can
# write to it.
COPY --from=build --chown=65532:65532 /out/data /data

USER 65532:65532
ENV SINJAL_DATA_DIR=/data
VOLUME ["/data"]
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/sinjal", "healthcheck"]

ENTRYPOINT ["/sinjal"]
CMD ["serve"]
