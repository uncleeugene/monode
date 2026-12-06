# Tor for momail: its SOCKS port for calls to .onion hosts, and a hidden
# service that forwards BinkP calls to momail. It shares momail's network
# (network_mode: service:momail), so both are on 127.0.0.1.
FROM alpine:latest
RUN apk --no-cache add tor
COPY tor/torrc /etc/tor/torrc
# Tor keeps its keys (your .onion address) in /var/lib/tor: a volume.
ENTRYPOINT ["tor", "-f", "/etc/tor/torrc"]
