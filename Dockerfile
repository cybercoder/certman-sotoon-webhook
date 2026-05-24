FROM golang:latest AS builder

ENV HOME=/
ENV CGO_ENABLED=0
ENV GOOS=linux

# ENV GOPROXY=http://192.168.251.12:8081/repository/golang/
# ENV GOSUMDB=off
# ENV GOTOOLCHAIN=local

WORKDIR /

COPY . .

RUN go build -trimpath -buildvcs=false -ldflags="-s -w" -o cm-sotoon-webhook .

FROM alpine:latest
RUN apk add ca-certificates
WORKDIR /
COPY --from=builder /cm-sotoon-webhook .
ENTRYPOINT ["/cm-sotoon-webhook"]
