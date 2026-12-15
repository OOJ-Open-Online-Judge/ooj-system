FROM alpine:latest

RUN apk update
RUN apk add --no-cache go=1.27.4-r0

COPY . /app

WORKDIR /app

RUN go build ./...

ENTRYPOINT [ "./api" ]