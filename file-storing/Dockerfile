FROM golang:1.26-bookworm
WORKDIR /src
COPY main.go .
RUN go build -o /usr/local/bin/file-storing main.go

WORKDIR /data
CMD ["/usr/local/bin/file-storing"]