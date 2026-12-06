# avocado, the BBS, built from its release tag on GitHub.

FROM golang:1.25-alpine AS build
RUN apk add --no-cache git
ARG AVOCADO_VERSION=v0.3.0
RUN git clone --depth 1 --branch "$AVOCADO_VERSION" https://github.com/uncleeugene/avocado.git /src/avocado \
 && cd /src/avocado \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/avocado .

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata && adduser -D -u 1000 ftn
COPY --from=build /out/avocado /usr/local/bin/
USER ftn
WORKDIR /home/ftn
# Telnet and the browser terminal.
EXPOSE 2323 8070
# It finds /etc/ftn/node.yaml without -c.
ENTRYPOINT ["avocado"]
