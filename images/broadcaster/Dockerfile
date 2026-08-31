FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /heartbeat-broadcaster .

FROM scratch
COPY --from=build /heartbeat-broadcaster /heartbeat-broadcaster
EXPOSE 8443
ENTRYPOINT ["/heartbeat-broadcaster"]
