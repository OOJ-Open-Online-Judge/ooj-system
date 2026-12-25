FROM golang:1.27

WORKDIR /usr/src/app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -v -o /usr/local/bin ./...

CMD [ "api" ]

FROM alpine:3.25

COPY --from=0 /usr/local/bin/api api
CMD [ "./api" ]