# Decisions

Short records of choices that are not obvious from the code. Newest last.
Reversing one means adding a new entry, not editing the old one.

## ADR-001: Standard library only, JSON config (2026-09-01)

Status: accepted. Recorded retroactively on 2026-09-29.

Context: pinghook is meant to be one static binary that anyone can build with
a stock Go toolchain. The obvious config format is YAML, which needs a
third-party parser. A line-oriented format avoids that but cannot express
per-target options cleanly.

Decision: no dependencies, and the config is JSON, decoded with
`DisallowUnknownFields`. Unknown fields and unknown values (check kinds,
severities) are a startup error. This is deliberate: a typo must never turn
a check off without anyone noticing.

Consequences: no comments in config files. Every new enum value needs a code
change, never just a config change.

## ADR-002: Severity has three levels; `critical` is rejected (2026-09-28)

Status: accepted.

Context: targets have a severity of `info`, `warn` or `page`. Only `page`
calls the webhook immediately; `warn` events are batched and sent every 10
minutes; `info` events are only logged. Dev proposed a fourth level,
`critical`, above `page` for "production is down" (commit "check: add
critical severity", reverted the next day).

Decision: no. `page` already means "wake someone up", and there is nothing
louder than that. A level above it would only mean "wake someone up harder",
and nobody could say what the on-call should do differently. Escalation when
a page is not acknowledged belongs in the webhook receiver, which knows about
acknowledgements; pinghook does not.

Consequences: severity stays a one-of-three enum. Anyone proposing a new level
should say what the receiver does differently for it.

## ADR-003: Remove the `icmp` check kind (2026-10-08)

Status: accepted. Replaces the icmp part of the first check kinds.

Context: `icmp` was added on 2026-09-14. It needs a raw socket, so it only
works as root or with CAP_NET_RAW. In the container deployment pinghook runs
as an unprivileged user, and every icmp target reported down and paged
(2026-10-07 made the error message clear, but the pages still happened).

Decision: pinghook runs without privileges, always. The `icmp` kind is
removed, and a config that still uses it fails at startup with an
explanation. Use `tcp` against a port that the host serves, or `http`.

Alternatives considered: unprivileged ICMP datagram sockets (depends on the
`net.ipv4.ping_group_range` sysctl, absent on some hosts and macOS differs);
shelling out to `ping` (a binary dependency, and output to parse).

Consequences: no way to monitor a host that exposes no TCP port.

## ADR-004: Webhook payload version 1 (2026-11-05)

Status: accepted.

Context: version 0 sent a bare event for a page and `{"batch": [...]}` for a
warn batch, so receivers had to guess which shape they got, and there was no
way to tell old from new when the shape changes.

Decision: every body is `{"version": 1, "events": [...]}`. A page is a body
with one event. `version` is bumped only when a receiver would notice, such as
a renamed or removed field; adding a field does not bump it.

Consequences: breaking for version 0 receivers. There were two (the chat
bridge and the on-call forwarder); both were updated in the same week, so
there is no compatibility mode.

## ADR-005: New targets default to `warn`, not `page` (2026-11-19)

Status: accepted. Changes the default introduced with the severity levels on 2026-09-22.

Context: `page` was the default so a forgotten severity could never be
missed. In practice people added targets (staging, tools, a status page for a
vendor) without thinking about severity, and October produced 42 pages, 31 of
them from targets nobody wanted to be woken for. People started muting the
channel, which is worse than missing an alert.

Decision: the default severity is `warn`. A target that should wake someone
up has to say `"severity": "page"`.

Consequences: configs without a severity now batch instead of paging. This is
called out in the changelog and the README.
