FROM golang:1.22-alpine AS build

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /usr/local/bin/api ./cmd/api

FROM alpine:3.20

WORKDIR /app

COPY --from=build /usr/local/bin/api /usr/local/bin/api

EXPOSE 8080

ENV PORT=8080
ENV WORKERS=20

ENTRYPOINT ["api"]
