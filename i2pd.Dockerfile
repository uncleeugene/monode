# i2pd for momail: its SOCKS proxy for calls to .i2p hosts, and a server
# tunnel that forwards BinkP calls to momail. It shares momail's network
# (network_mode: service:momail), so both are on 127.0.0.1.
FROM alpine:latest
RUN apk --no-cache add i2pd
COPY i2pd/tunnels.conf /etc/i2pd/tunnels.conf
# i2pd keeps its keys (your .b32.i2p address) in /var/lib/i2pd: a volume.
# certsdir: the package's reseed certificates (with its own datadir i2pd
# would look for them there).
ENTRYPOINT ["i2pd", "--datadir=/var/lib/i2pd", "--certsdir=/usr/share/i2pd/certificates", \
    "--tunconf=/etc/i2pd/tunnels.conf", \
    "--socksproxy.enabled=true", "--socksproxy.address=127.0.0.1", "--socksproxy.port=4447", \
    "--httpproxy.enabled=false", "--http.address=127.0.0.1", "--http.port=7070"]
