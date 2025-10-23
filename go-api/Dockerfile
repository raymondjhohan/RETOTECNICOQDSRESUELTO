FROM golang:1.21-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy
RUN go build -o /go-api

FROM alpine:3.18
COPY --from=build /go-api /go-api
EXPOSE 8080
ENTRYPOINT ["/go-api"]
