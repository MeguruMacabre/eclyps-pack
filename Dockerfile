FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY third_party ./third_party
RUN go mod download
COPY internal ./internal
COPY cmd/repository ./cmd/repository
RUN CGO_ENABLED=0 go build -tags nomsgpack -trimpath -ldflags="-s -w" -o /repository ./cmd/repository

FROM alpine:3.23
RUN addgroup -S eclyps && adduser -S -G eclyps eclyps && mkdir /data && chown eclyps:eclyps /data
COPY --from=build /repository /usr/local/bin/eclyps-repository
USER eclyps
ENV GIN_MODE=release ECLYPS_REPOSITORY_ADDR=0.0.0.0:8080 ECLYPS_REPOSITORY_DATA_DIR=/data
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["eclyps-repository"]
