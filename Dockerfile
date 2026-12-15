# syntax=docker/dockerfile:1

##
## STEP 1 - BUILD
##
FROM golang:1.26-alpine AS builder

LABEL maintainer="David Drugeon-Hamon <zebeurton@gmail.com>"

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

# Copy the code into the container.
COPY . .

# Set necessary environment variables needed for our image and build the Create Go App CLI
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
ARG VERSION=dev
RUN go build -ldflags="-s -w -X github.com/ddrugeon/terrafactor/version.Version=${VERSION}" -o terrafactor main.go

##
## STEP 2 - DEPLOY
##
FROM scratch

# Copy binary and config files from /build to root folder of scratch container.
COPY --from=builder ["/build/terrafactor", "/"]

# Set entry point.
ENTRYPOINT ["/terrafactor"]
