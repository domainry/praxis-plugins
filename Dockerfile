FROM golang:1.25 AS builder
WORKDIR /src
COPY backend/go.mod backend/go.sum ./backend/
RUN cd backend && go mod download
COPY backend ./backend
RUN cd backend && CGO_ENABLED=0 GOOS=linux go build -o /out/praxis-plugins ./cmd/praxis-plugins
RUN mkdir -p /rootfs/var/lib/praxis-plugins/blobs && chown -R 10007:10007 /rootfs/var/lib/praxis-plugins

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /rootfs/var/lib /var/lib
COPY --from=builder /out/praxis-plugins /usr/local/bin/praxis-plugins
WORKDIR /var/lib/praxis-plugins
ENV PRAXIS_PLUGINS_ADDR=0.0.0.0:31950
USER 10007:10007
EXPOSE 31950
ENTRYPOINT ["/usr/local/bin/praxis-plugins"]
