# Copyright IBM Corp. 2014, 2026

FROM golang:1.24 AS build
WORKDIR /src
COPY main.go .
RUN CGO_ENABLED=0 go build -o /app main.go

FROM scratch
COPY --from=build /app /app
EXPOSE 9000
ENTRYPOINT ["/app"]
