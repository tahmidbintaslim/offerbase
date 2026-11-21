# Build the web UI, embed it in the Go binaries, ship them in a minimal non-root image.
FROM node:22 AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY api/openapi.yaml /src/api/openapi.yaml
COPY web/ ./
RUN npm run build

FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X github.com/offerbase/offerbase/internal/mcpserver.Version=${VERSION}" -o /out/offerbase ./cmd/offerbase \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X github.com/offerbase/offerbase/internal/mcpserver.Version=${VERSION}" -o /out/offerbase-mcp ./cmd/offerbase-mcp

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/offerbase /out/offerbase-mcp /
EXPOSE 8080
ENTRYPOINT ["/offerbase"]
