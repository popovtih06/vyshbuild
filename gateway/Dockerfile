FROM golang:1.26-bookworm
WORKDIR /src
COPY main.go .
RUN go build -o /usr/local/bin/gateway main.go

WORKDIR /data
RUN mkdir -p submissions
CMD ["/usr/local/bin/gateway"]