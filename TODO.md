# TODO: monode

What to try on the live node, then open ends, then what is done. Each
program keeps its own TODO.

## Try on the node

The node rebuilt from monode: momail 0.8.3-alpha, motoss 0.4.2, moread
0.6.4 (all three accept the `bbs` section; moread's shared packages come
from ftnkit 0.1.0). Nothing here was tried outside tests.

Live tests that reach the network post only to 85.talks and send netmail
only to 2:5083/85; point 2:5083/85.100 is for testing. Scratch configs
otherwise get made-up hosts and passwords.

- **The base upgrade (motoss):** the first container to open it adds the
  two indexes of format 1.1 (a second or two on 840 MB). Then delete a
  few hundred messages in moread: should take well under a second. If one
  transaction per message is still slow, add a batch delete to motoss.
- **Tor and I2P (momail, the `tor` and `i2pd` containers):** a call to a
  `.onion` link, being called at your own `.onion` (`data/tor` must be
  `chmod 700`), the same for I2P. The README's I2P address command
  assumes i2pd's console page `?page=i2p_tunnels` (unconfirmed).
- **TLS (momail):** `tls_port: 24553`, then a call from another TLS
  mailer (BinkIT, Mystic, NetBBS) and to one (`tls: pinned`). A plain
  session with a live binkd, to see it ignore `BINKPS:24553` (its source
  says it does).
- **`analyze_logs.py` (momail):** whatever runs it (the "Mailer
  statistics" posts?) must be given `sessions.jsonl`; `session.log` gets
  no new sessions since momail 0.6.2-alpha (and is gone from
  `~/fido/momail/config.yaml`, kept as `config.yaml.bak`). The old
  `session.log` can then be deleted.

## Open

Nothing at the moment.

## Done

- The momail image has momail 0.8.5-alpha's `analyze_logs.py` (and
  python3 for it): `docker compose exec momail analyze_logs.py`. monode
  0.2.2. The image was not built here (no Docker on this machine).
- The reference routes every point (2:5083/85.*) with `via: noroute`,
  `flavor: hold`, before the catch-all, and says netmail to the node's own
  addresses is never routed (motoss 0.4.3). monode 0.2.1 (PR #9).
- monode 0.2.0: momail 0.8.3-alpha, motoss 0.4.3, moread 0.7.0,
  avocado 0.4.3.
- moread 0.7.0 and avocado 0.4.3 (ftnkit 0.1.1: CHRS IBMPC read as
  CP866, not CP437; moread's charset pickers in the reader and editor):
  compose tags, image names, the Dockerfile tag and go.mod.
- avocado 0.4.2 (netmail apart from the mailbox, `netmail_level`) and
  motoss 0.4.3 (local netmail to the node itself stays here): Dockerfile
  tags, image name and go.mod; the reference shows `bbs.netmail_level`.
- avocado 0.4.1 (private messages in a local area of their own): the
  Dockerfile tag, image name and go.mod; the reference declares
  BBS.PRIVATE in tosser.areas (type: local) and shows
  `bbs.private_area`.
- monode 0.1.0, the first tagged release: momail 0.8.3-alpha, motoss
  0.4.2, moread 0.6.4, avocado 0.4.0.
- avocado 0.4.0 (files: file areas, browser and ZModem downloads):
  Dockerfile tag, image name and go.mod; the reference's bbs section has
  `web_url`, the Files settings (`file_areas`, `file_groups`,
  `files_charset`) and the download limits in `levels`; the compose file
  shows a read-only volume for the sysop's own file folders; the README
  says how files work in Docker (2026-12-07).

- avocado 0.3.2 (0.3.1: the modem's speaker in the browser terminal;
  0.3.2: a caller is told when a system error ends the call): Dockerfile
  tag, image name and go.mod (2026-12-07).

### The BBS container (2026-12-06)

- avocado 0.3.0 behind the `bbs` profile: `avocado.Dockerfile` builds its
  tag; telnet on 23, the browser terminal on 127.0.0.1:8070; data
  writable (it posts and raises the poke flag), config read-only.
- Both examples have a `bbs` section (`data_dir` in the data folder,
  `mailer.url` on the compose network); the README has "The BBS"; the
  tests load the examples and the reference with avocado and check that
  the reference has every avocado setting (`minutes_per_call` was
  missing).

### BinkP over TLS, Tor and I2P

- Port 24553 published for momail's `tls_port`; `node.reference.yaml`
  and the README document `tls_port`, `tls_announce_port`, the links'
  `tls` and Forget TLS. Builds momail 0.8.2-alpha.
- `tor` and `i2pd` containers as compose profiles sharing momail's
  network (SOCKS on 127.0.0.1; hidden service / server tunnel forwarding
  24554 to momail); README section "Tor and I2P".

### The Docker setup in its own project

github.com/uncleeugene/monode: the compose file and `momail.Dockerfile`
(moved from motoss's `docker/`), `node.reference.yaml` (moved from
motoss), and new `examples/node.yaml` (uplink, downlink, point) and
`examples/point.yaml` (one boss, polled hourly with `action: "poll ..."`,
routes through it, `autocreate`), with made-up addresses and passwords.
`config/` holds the real `node.yaml` and is ignored by git. Its tests load
the examples and the reference with motoss and check the reference names
every motoss setting. motoss, momail and moread link there.

### Node suite: momail + motoss + moread

Released in motoss 0.4.0, momail 0.5.0-alpha and moread 0.4.0.

- **Talking to each other.** motoss `--json` reports each run; momail runs
  the tosser as one job (after sessions that brought files, semaphores,
  tasks, the API action `toss`; requests during a run fold into one more)
  and announces sessions and tosses on `GET /api/stream`; moread, with
  `mailer: {url, token}`, asks momail to toss and shows what it does
  (status bar, Mailer dialog). New mail needs nothing: moread watches the
  shared SQLite base (`PRAGMA data_version`).
- **One configuration, found without `-c`.** `node.yaml`
  (motoss `docs/node-config-spec.md`; examples in monode): `node`,
  `paths` and `links` shared, a section per program; looked up through
  `$<PROGRAM>_CONFIG`, `$FTN_CONFIG`, the program's own file,
  `~/.config/ftn/node.yaml`, `/etc/ftn/node.yaml`. `motoss node-config`
  writes it from a node's files so that every program reads exactly what
  it read before.

Decisions:

- motoss stays a separate program, not part of momail: it works just as
  well on its own and stays usable with other mailers. momail runs it and
  reads its report.
- HTTP with a token between the programs. Not used: message brokers (one
  more service on a hobby node), gRPC (heavy, not for browsers), Unix
  sockets (awkward across containers), requests through the SQLite base
  (momail would depend on the base format).
- `paths.outbound` is the root (momail's meaning; motoss uses its
  `outbound` folder). `temp_inbound` is never shared: the programs mean
  different things by it. The link `password` is shared, with
  `mailer.password` / `tosser.password` to set them apart.
- Semaphores stay, for nodes that run only the mailer or only the reader.
