FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal internal
COPY cmd cmd
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/...
FROM alpine:3.22
COPY --from=build /out/ /usr/local/bin/
