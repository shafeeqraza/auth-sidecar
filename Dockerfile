FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/render ./cmd/render
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /render ./cmd/render

FROM envoyproxy/envoy:v1.40.2@sha256:8de97e654644827d62afdbf7e1d3dc9fee01a8690d410dd1c63a30dc6b6cecbb
COPY --from=build /render /usr/local/bin/pmf
COPY config/ /opt/pmf/config/
COPY filters/ /opt/pmf/filters/
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/pmf"]
CMD ["serve"]
