# syntax=docker/dockerfile:1.7
FROM golang:1.27.5-alpine AS builder
WORKDIR /src/praxis-plugins
COPY backend/go.mod backend/go.sum ./
COPY backend/cmd ./cmd
COPY backend/internal ./internal
RUN mkdir -p /out /rootfs/var/lib/praxis-plugins \
    && chown 10007:10007 /rootfs/var/lib/praxis-plugins \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/praxis-plugins ./cmd/praxis-plugins

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /rootfs/var/lib /var/lib
COPY --from=builder /out/praxis-plugins /usr/local/bin/praxis-plugins
WORKDIR /var/lib/praxis-plugins
ENV PRAXIS_PLUGINS_ADDR=0.0.0.0:31950
USER 10007:10007
EXPOSE 31950
ENTRYPOINT ["/usr/local/bin/praxis-plugins"]
