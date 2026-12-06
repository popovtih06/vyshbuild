FROM golang:1.26-bookworm
WORKDIR /src
COPY main.go .
RUN go build -o /usr/local/bin/file-analysis main.go

WORKDIR /data
RUN mkdir -p reports
CMD ["/usr/local/bin/file-analysis"]