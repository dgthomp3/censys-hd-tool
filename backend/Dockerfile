FROM golang:1.25.2-alpine AS build
RUN apk add --no-cache build-base sqlite-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o server ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/server /app/server
VOLUME ["/data"]
ENV HOSTDIFF_DB=/data/hostdiff.db
EXPOSE 8080
ENTRYPOINT ["/app/server"]