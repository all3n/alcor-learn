FROM node:24-alpine AS web
WORKDIR /src
RUN corepack enable && corepack install -g pnpm@10.10.0
COPY web/package.json web/pnpm-lock.yaml ./web/
RUN pnpm -C web install --frozen-lockfile
COPY api ./api
COPY web ./web
RUN pnpm -C web build

FROM golang:1.27-alpine AS server
WORKDIR /src
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_TIME=unknown
COPY server/go.mod server/go.sum ./server/
RUN cd server && go mod download
COPY server ./server
COPY --from=web /src/web/dist ./server/internal/webui/dist
RUN cd server && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/all3n/alcor-learn/server/internal/buildinfo.Version=${VERSION} -X github.com/all3n/alcor-learn/server/internal/buildinfo.Commit=${COMMIT} -X github.com/all3n/alcor-learn/server/internal/buildinfo.BuildTime=${BUILD_TIME}" -o /out/alcor ./cmd/alcor

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/alcor /usr/local/bin/alcor
COPY config.example.yaml /etc/alcor/config.yaml
VOLUME ["/data"]
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/alcor", "--config", "/etc/alcor/config.yaml"]
CMD ["serve"]
