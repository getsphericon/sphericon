---
status: accepted
build: done
---

# A database is tied to its encryption key, and a server with another key does not start

## Context

`SPHERICON_ENCRYPTION_KEY` seals the secrets the database stores: the credentials of Integrations, DKIM
keys, webhook secrets, second factors. The start checked only that the value is a keyset. A Self-hoster who
restored a dump beside a freshly generated key, or lost the environment file and made a new one, got a
server that started, looked healthy, failed at the first send or sign-in with a decryption error, and
sealed new secrets under the second key next to those it could not read.

## Decisions

- **The Instance state row holds a check value**, a constant text sealed under the key
  (`instance_state.encryption_key_check`). The first start on a database writes it, so the key of that start
  is the database's. Of two servers that start at once with different keys, one writes it and the other is
  refused.
- **A server whose keyset does not open the check value does not start.** It is checked before a listener
  or a job runs. The message names both ways out: the key that belongs to the database, or `adopt`.
- **The check asks whether the keyset opens the value, not whether it is the same keyset**, so a rotated one
  fits. `encryption-key reencrypt` seals the check value again with the other secrets, so the retired
  keyset fits too.
- **`sphericon encryption-key adopt` is the way on without the old key.** It seals the check value under the
  configured key and touches no other secret: what the lost key sealed stays unreadable until it is entered
  again. It is a command and not a variable, which would stay set and switch the check off for good.
- **A database that has secrets and no check value takes the key of its next start**, without trying it on a
  stored secret: until 1.0 nothing is written for the data of earlier releases (ADR 0200).
- `sphericon doctor` compares the key with the database and writes nothing.

## Considered and left out

- **A fingerprint of the key in the database.** It would have to list every key of the keyset and follow
  each rotation; a sealed value follows by itself.
- **A warning instead of a refusal.** A server that runs on goes on sealing secrets under the wrong key, and
  each one makes the way back to the right key lose more.
