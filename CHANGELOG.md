# Changelog

## 0.1.0 (2026-11-27)

First tagged state of pinghook.

- Check kinds: `http`, `tcp`, `dns`. (`icmp` existed briefly and was removed,
  ADR-003.)
- Severities: `info`, `warn`, `page`. Only `page` calls the webhook at once;
  `warn` is batched every 10 minutes (ADR-002).
- Webhook payload is version 1 (ADR-004). Receivers of the old bare-event
  format must update.
- **Behaviour change:** targets without a `severity` default to `warn`, not
  `page` (ADR-005). Add `"severity": "page"` to targets that must wake someone.
- `pinghook -check` validates a config and exits.
