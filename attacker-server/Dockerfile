FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/attacker-server .

FROM alpine:3.20
COPY --from=build /out/attacker-server /usr/local/bin/attacker-server
VOLUME /data
EXPOSE 4000
ENTRYPOINT ["/usr/local/bin/attacker-server"]
