# The Outside server: one static program with the web page inside.
#
# Build from the repository root: podman build -f image/Dockerfile -t outside .
FROM docker.io/library/node:22-alpine AS web
RUN npm install -g typescript@6.0.3
WORKDIR /src
COPY web web
RUN tsc -p web

FROM docker.io/library/golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /out/outsided ./cmd/outsided && mkdir /out/data

FROM scratch
LABEL org.opencontainers.image.title="outside" \
      org.opencontainers.image.description="The weather and the air outside: web page and sync of places" \
      org.opencontainers.image.source="https://github.com/snonux/outside" \
      org.opencontainers.image.licenses="MIT"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/outsided /outsided
COPY --from=build --chown=1000:1000 /out/data /data
COPY LICENSE /LICENSE
USER 1000:1000
EXPOSE 8080
VOLUME /data
CMD ["/outsided"]
