FROM golang:1.27

WORKDIR /usr/src/app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -v -o /usr/local/bin/ooj main.go

FROM alpine:3.25

COPY --from=0 /usr/local/bin/ooj ooj

ENTRYPOINT [ "./ooj" ]