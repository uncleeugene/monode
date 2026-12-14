# monode

A FidoNet node, or point, in Docker: the mailer, the tosser and the reader
in two containers, with one configuration file for all of them, and, if
you want one, a BBS in a third.

| Part | What it does |
|---|---|
| [momail](https://github.com/uncleeugene/momail) | the mailer: BinkP sessions with your links, the outbound queue, a web dashboard and an API. It runs the tosser. |
| [motoss](https://github.com/uncleeugene/motoss) | the tosser: unpacks and tosses incoming mail into an SQLite message base, packs outgoing mail, areafix and filefix. |
| [moread](https://github.com/uncleeugene/moread) | the reader: read and write echomail and netmail in a browser, in the spirit of GoldED. |
| [avocado](https://github.com/uncleeugene/avocado) | the BBS (optional): callers by telnet or a browser terminal read and write your echoes and send each other private messages. |

![moread in its GoldED theme: areas, a threaded message list, a message with its quote](screenshots/moread-golded.png)

*moread in its GoldED theme, three columns, threads on.*

![momail's dashboard: the outbound queue, jobs, recent sessions](screenshots/momail-overview.png)

*momail's dashboard: mail waiting to go out, jobs with their last runs, and recent sessions.*

![momail's traffic charts: bytes and sessions per day](screenshots/momail-traffic.png)

*momail's traffic for the last 30 days.*

(The node, people and traffic in the screenshots are made up.)

All of them read the same `node.yaml`. Its format is described in motoss's
[node configuration spec](https://github.com/uncleeugene/motoss/blob/main/docs/node-config-spec.md).

## What is here

| File | |
|---|---|
| [`docker-compose.yaml`](docker-compose.yaml) | the services, their ports and folders |
| [`momail.Dockerfile`](momail.Dockerfile) | momail with motoss in one image (momail runs the tosser, so it lives in the mailer's container) |
| [`avocado.Dockerfile`](avocado.Dockerfile) | optional: avocado, the BBS |
| [`tor.Dockerfile`](tor.Dockerfile), [`tor/torrc`](tor/torrc) | optional: Tor for momail (calls to .onion hosts, a hidden service for yours) |
| [`i2pd.Dockerfile`](i2pd.Dockerfile), [`i2pd/tunnels.conf`](i2pd/tunnels.conf) | optional: i2pd for momail, the same for I2P |
| [`node.reference.yaml`](node.reference.yaml) | every setting of the four programs, with what it does, its default, and how the programs work together |
| [`examples/node.yaml`](examples/node.yaml) | a node: an uplink, a downlink, a point, a few areas |
| [`examples/point.yaml`](examples/point.yaml) | a point: one boss, which it polls for mail |
| `config/` | where your `node.yaml` goes (ignored by git: it holds every password) |

The two containers:

- **momail**: the mailer, with **motoss** in the same image. momail runs
  motoss after sessions that brought files, when moread asks, and on a
  schedule.
- **moread**: the reader, built from its own repository.

Docker restarts each on its own and keeps their logs apart; restarting one
does not stop the other.

## Setting up

1. **The configuration.** Copy an example and fill it in:

   ```
   cp examples/node.yaml config/node.yaml      # or examples/point.yaml
   ```

   Change the node (or point) address, your links, their passwords and
   hosts, your areas, and `mailer.api_token`. The addresses, hosts and
   passwords in the examples are made up. `node.reference.yaml` explains
   every setting.

   If your node already runs momail, motoss and moread with their own files,
   write `node.yaml` from them instead:

   ```
   motoss node-config --mailer config.yaml --tosser motoss.yaml --reader moread.yaml -o config/node.yaml
   ```

   then change its paths to the containers' (`/home/ftn/data/...`) and keep
   the settings the examples mark "Docker" (`reader.listen`,
   `reader.mailer.url`, `mailer.api_token`).

2. **The data folder**, owned by the containers' user (uid 1000), and a
   private configuration:

   ```
   mkdir -p data/{mail,nodelist,flags,outbound} data/inbound/{unprotected,partial,temp}
   sudo chown -R 1000:1000 data config
   chmod 600 config/node.yaml
   ```

   Existing mail and outbound go in `data`, under the paths `node.yaml`
   gives (`data/mail/msgbase.sqlite` and so on).

3. **Start**, and set moread's password from the setup code in its log:

   ```
   docker compose up -d --build
   docker compose logs moread
   ```

   Then open http://127.0.0.1:8090.

## A point

`examples/point.yaml` is a point of a node: its only link is the boss.

- momail calls the boss every hour (a task with `action: "poll ..."`), and
  at once when you have written something.
- All netmail is routed through the boss, and areas the boss sends are
  created by themselves (`autocreate`).
- Nobody calls a point, so the BinkP port need not be published: remove
  `24554:24554` from `docker-compose.yaml`.

## BinkP over TLS

Set `tls_port: 24553` in the `mailer` section and momail answers BinkP
over TLS there too (the compose file publishes the port). It makes a
self-signed certificate in `data/logs` unless you give one (`tls_cert`,
`tls_key`). Other momails that call you learn this in the session and call
over TLS from then on; for other mailers, give your links port 24553 for
TLS. If you publish it at another number (`443:24553`, say), set
`tls_announce_port` to that number, so other momails learn the right port.
A link with a new certificate is accepted again with **Forget TLS** on the
Links tab of momail's dashboard. To call a link over TLS, set `tls: pinned` (or `verified` for a
certificate from a certificate authority) in its `mailer` block.

## Tor and I2P

momail can call links at `.onion` and `.i2p` addresses, and be called at
addresses of its own there. Two optional containers do the network part;
each shares momail's network, so they talk over 127.0.0.1.

1. Create their folders, owned by the containers' user, and private (Tor
   refuses a key folder others can read):

   ```
   mkdir -p data/tor data/i2pd
   chmod 700 data/tor data/i2pd
   sudo chown 1000:1000 data/tor data/i2pd
   ```

2. Tell momail where they are, in the `mailer` section of `node.yaml`:

   ```yaml
   mailer:
     tor_proxy: 127.0.0.1:9050
     i2p_proxy: 127.0.0.1:4447
   ```

   A link whose `host` ends in `.onion` or `.i2p` is then called through
   the right one; `proxy: tor` in a link's `mailer` block sends any link
   through Tor.

3. Start them with the rest:

   ```
   docker compose --profile tor --profile i2p up -d --build
   ```

4. Your addresses, to give to your links:
   - Tor: `cat data/tor/binkp/hostname`
   - I2P: `docker compose exec i2pd wget -qO- 'http://127.0.0.1:7070/?page=i2p_tunnels' | grep -o '[a-z2-7]*\.b32\.i2p'`

   Both forward port 24554 to momail. They keep their keys in `data/tor`
   and `data/i2pd`: back them up, or your addresses change.

Recreating momail's container (a new image, say) cuts the two off its
network: recreate them too (`docker compose --profile tor --profile i2p
up -d`).

## The BBS

avocado is optional, behind the `bbs` profile:

```
docker compose --profile bbs up -d --build
docker compose logs avocado     # the setup code for the sysop's first call
```

Call it (`telnet localhost`, or http://localhost:8070 in a browser), log
in with `node.sysop`'s name and give the setup code: that makes the
sysop's account. `*` in the main menu is the sysop menu, where you
validate new callers.

Its settings are the `bbs` section of `node.yaml` (the examples have one;
`node.reference.yaml` has them all). It takes the node's name, sysop,
addresses, message base and the poke flag from the shared sections, and
momail's API token from `mailer`. In Docker it needs two settings of its
own, which the examples set:

- `data_dir: /home/ftn/data/bbs`: its users and calls (the config folder
  is read-only for it);
- `mailer.url: http://momail:8080`: where it asks for a toss after callers
  post.

Telnet is published on port 23, open to the network; the browser terminal
on 127.0.0.1:8070, for a reverse proxy with HTTPS in front. Behind a proxy
on another machine, set `trusted_proxies` to the proxy's address as it
arrives here, and `telnet_proxy_protocol: true` if the proxy sends the
PROXY protocol (nginx's `stream` with `proxy_protocol on`); avocado's
README has nginx examples. Without them every caller seems to come from
the proxy, and they share one limit per address and one lock-out.

Files (F in the BBS's main menu): motoss's file echoes are file areas by
themselves, and the container sees them, as the file base is under
`data`. Folders of your own go in `bbs.file_areas`; one outside `data`
needs a volume of its own in the compose file (read-only is enough).
Telnet callers download by ZModem; set `bbs.web_url` to the browser
terminal's public address to offer them a browser link as well.

## Notes

- **`config` is mounted as a folder**, writable for momail's container:
  motoss saves areafix subscriptions and new areas by writing a new file
  beside `node.yaml` and renaming it over the old one, which a single-file
  mount refuses. moread mounts it read-only.
- **momail reloads** only when its own part of `node.yaml` changes, so
  motoss's areafix edits do not restart the mailer.
- **momail's API** is reachable only on the compose network (moread uses
  it as `http://momail:8080`). Publish `127.0.0.1:8080:8080` in the compose
  file to use momail's dashboard from the host.
- **moread** is published on 127.0.0.1 only. To reach it from elsewhere,
  put a reverse proxy with HTTPS in front and set `secure_cookie: true` in
  the `reader` section.
- **The first toss** with `search_index: true` builds the full-text index
  of the whole message base, silently; on a big base that takes minutes.
  Later runs only index new mail.
- **Time zone:** `TZ` in `docker-compose.yaml`.
- **Versions:** `MOMAIL_VERSION` and `MOTOSS_VERSION` in
  `momail.Dockerfile`, moread's tag and `VERSION` in its `build:`
  section of `docker-compose.yaml`, and `AVOCADO_VERSION` in
  `avocado.Dockerfile` (keep the `avocado` image's tag with it).
- **A shell** in the mailer's container: `docker compose exec momail bash`.
  Jobs and tasks can run bash scripts.
- **Session statistics:** `docker compose exec momail analyze_logs.py`
  (add `--hours 48`, or `--help` for more). momail's analyzer finds
  `/etc/ftn/node.yaml` and the session history momail keeps beside its
  `log_file`, as momail does.

## Tests

`go test ./...` loads both examples and the reference with motoss, momail
and avocado, and checks that the reference mentions every setting motoss
and avocado have.
The versions tested are the ones in `go.mod`.

## License

MIT
