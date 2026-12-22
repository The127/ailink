# Both build stages run on the builder's own platform and cross compile, because
# emulating another one is slow.
FROM --platform=$BUILDPLATFORM docker.io/library/node:26-alpine AS ui
WORKDIR /src/ui
RUN npm install --global pnpm@12.9.0
COPY ui/package.json ui/pnpm-lock.yaml ui/pnpm-workspace.yaml* ./
RUN pnpm install --frozen-lockfile
COPY ui/ ./
RUN pnpm build

FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5-alpine AS server
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# golinq has to run here, so it is built for this platform and then builds for the target.
RUN go build -o /bin/golinq github.com/The127/golinq/cmd/golinq
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH /bin/golinq build -trimpath -o /out/ailink .
RUN mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.title=ailink
COPY --from=server /out/ailink /app/ailink
COPY --from=server --chown=nonroot:nonroot /out/data /data
COPY --from=ui /src/ui/dist /app/ui
ENV AILINK__LISTEN_ADDRESS=0.0.0.0:8765 AILINK__DATABASE__PATH=/data/ailink.db AILINK__UI__DIR=/app/ui
EXPOSE 8765
ENTRYPOINT ["/app/ailink", "serve"]
