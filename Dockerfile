# syntax=docker/dockerfile:1
# Multi-stage build: web assets -> static Go binary -> minimal runtime.
# Stage 1 builds the Vue admin UI into internal/web/dist.
FROM node:22-alpine AS webbuilder
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2 builds a fully static Go binary with version ldflags injection.
FROM golang:1.26-alpine AS gobuilder
WORKDIR /src
ARG VERSION=dev
ARG COMMIT=none
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Replace any host dist snapshot with the freshly built one from stage 1.
COPY --from=webbuilder /src/internal/web/dist internal/web/dist
RUN go build -trimpath -ldflags "-s -w -X github.com/seedpilot/seedpilot/internal/version.Version=${VERSION} -X github.com/seedpilot/seedpilot/internal/version.Commit=${COMMIT}" -o /out/seedpilot ./cmd/seedpilot

# Stage 3: minimal non-root runtime image.
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 1000 seedpilot
COPY --from=gobuilder /out/seedpilot /usr/local/bin/seedpilot
USER seedpilot
WORKDIR /data
ENV SEEDPILOT_DB=/data/seedpilot.db
EXPOSE 8900
ENTRYPOINT ["/usr/local/bin/seedpilot"]
CMD ["serve", "--config", "/data/config.yaml"]
