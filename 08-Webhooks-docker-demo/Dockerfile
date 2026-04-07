FROM golang:1.22 AS builder

LABEL maintainer="mail@host.tld"
LABEL stage=builder

# Set up execution environment in container's GOPATH
WORKDIR /go/src/app/cmd/server

# Copy relevant folders into container
COPY ./cmd /go/src/app/cmd
COPY ./handlers /go/src/app/handlers
COPY ./webhooks /go/src/app/webhooks
COPY ./go.mod /go/src/app/go.mod

# Compile binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -o server

# Indicate port on which server listens
EXPOSE 8080

# Instantiate binary
CMD ["./server"]
