# pinghook

A small uptime checker: it probes a list of targets on an interval and posts
a webhook when one of them changes state. Go 1.22+, standard library only.

## Quick start

    go build -o pinghook ./cmd/pinghook
    cp pinghook.example.json pinghook.json
    ./pinghook -config pinghook.json

Check a config without running it with `./pinghook -config pinghook.json -check`.

Stop it with Ctrl-C or SIGTERM.

## Configuration

The config is JSON: the standard library has no YAML parser and a config file
is not worth a dependency (ADR-001). It is strict on purpose. Unknown fields
and unknown values are a startup error, because a typo in `"kind"` that
silently turns a check off is worse than a daemon that refuses to start.

| field | meaning |
| --- | --- |
| `interval` | how often to check, e.g. `30s`; default `1m`, minimum `1s` |
| `webhook` | URL that receives the alerts |
| `targets[].name` | unique name of the target |
| `targets[].kind` | how to probe it, see below |
| `targets[].addr` | what to probe; its meaning depends on the kind |
| `targets[].timeout` | optional, default `5s` |
| `targets[].severity` | optional, one of `info`, `warn`, `page`; default `warn` |

See `pinghook.example.json` for a complete file.

## Check kinds

- `http`: `addr` is a URL. Up when a GET answers with a status from 200 to 399.
- `tcp`: `addr` is `host:port`. Up when a connection opens.
- `dns`: `addr` is a hostname. Up when it resolves to at least one address with the system resolver.

Only these kinds exist. Anything else, including a kind that used to exist,
is rejected when pinghook starts.

## Severity

Every target has a `severity`, one of `info`, `warn`, `page`. It decides what
happens when the target changes state:

- `page`: the webhook is called immediately. Use it for things that should
  wake someone up.
- `warn`: the event is queued and sent in one batch every 10 minutes.
- `info`: logged, never sent.

The default is `warn`. There is deliberately no level above `page` (docs/decisions.md, ADR-002).

Before November 2026 the default was `page`; targets that relied on it are now
batched. Set `"severity": "page"` explicitly to keep the old behaviour (ADR-005).

## Webhook

pinghook POSTs JSON. The body always has the same shape: a `version` and a
list of `events`. A page alert has one event; a warn batch has as many as were
queued.

    {
      "version": 1,
      "events": [
        {
          "target": "api",
          "kind": "http",
          "severity": "page",
          "up": false,
          "error": "unexpected status 503",
          "at": "2026-11-05T09:14:03Z"
        }
      ]
    }

`version` changes only when the shape changes in a way a receiver would
notice; new fields are added without a bump (ADR-004). Version 0, which
had no `version` field and sent a bare event, is gone.

## Layout

    cmd/pinghook      entry point: flags, signals, wiring
    internal/config   JSON config loading and validation
    internal/check    probes: one file per check kind
    internal/notify   severity, the webhook payload, and warn batching
    internal/monitor  the loop: run checks, notify on state change

`check` knows how to probe and nothing about alerting; `notify` knows how to
alert and nothing about probing. `monitor` is the only place that knows both.

## Contributing

See CONTRIBUTING.md. Why things are the way they are is in docs/decisions.md.
