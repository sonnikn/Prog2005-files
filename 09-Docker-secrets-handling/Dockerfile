FROM golang:1.22 AS builder

LABEL maintainer="mail@host.tld"
LABEL stage=builder

# Set up execution environment in container's GOPATH
WORKDIR /go/src/demoapp

# Copy relevant folders into container
COPY . /go/src/demoapp
COPY ./handler /go/src/demoapp/handler

# Compile binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -o executable

# Define exposed port
EXPOSE 8080

# Instantiate binary
ENTRYPOINT ["./executable"]
