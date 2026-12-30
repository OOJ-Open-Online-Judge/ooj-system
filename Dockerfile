FROM golang:1.27

WORKDIR /usr/src/app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -v -o /usr/local/bin/ooj main.go

FROM alpine:3.25

WORKDIR /home

COPY --from=0 /usr/local/bin/ooj ooj
COPY --from=0 /usr/src/app/config.yaml config.yaml

RUN mkdir migrations
COPY --from=0 /usr/src/app/migrations migrations


ENTRYPOINT [ "./ooj" ]