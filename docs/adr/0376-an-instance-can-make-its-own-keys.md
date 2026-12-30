---
build: done
---

# An Instance can make its own keys, for a new database only

The exception to [[0172-the-configuration-is-the-process-environment-read-by-one-library]]: two values also come
from files the Instance wrote itself.

## Context

Before a first start a Self-hoster had to make two random values, the encryption key and the JWT secret, with two
commands, and paste them into a file. Neither is a choice: any random value does, as long as it stays the
same. What makes a program that generates its key dangerous is the second key, made over a database whose
secrets were sealed under the first, when a volume or a file was lost.

## Decisions

- **The keys are in `keys/` inside `SPHERICON_DATA_DIR`**, the directory of all the Instance's own files, which is off by
  default ([[0378-one-data-directory-and-a-database-start-an-instance]]). With it, a server that has no
  `SPHERICON_ENCRYPTION_KEY` or `SPHERICON_JWT_SECRET` makes the missing one in a file there and reads it from then on.
  Without it both variables are required, as before.
- **Keys are made for a new database only.** The Instance state row says that a server has started on it. When it is
  there and a key is not, the start is refused and nothing is made, for the JWT secret too: a new one would sign
  everyone out and break the tracking links in sent mail.
- **The environment wins over a file.** A wrong key in the environment does not get through: the check value of
  [[0375-a-database-is-tied-to-its-encryption-key]] refuses it, and lets a rotated keyset pass, which a
  comparison of the variable with the file would not.
- **Only a server makes keys.** Every other command that needs one refuses until a server has started.
  `sphericon migrate` needs none: it reads the address of the database alone.
- **`sphericon keys` prints both keys as lines of an `.env` file**, whichever way they came, for a backup or a move to
  the environment. The image has no shell to read the files with. The log of the first start names the command and
  never a key.
- **Only these two values have a file.** It is no `_FILE` sibling for the other secrets: those are given to the
  Self-hoster by somebody else, and cannot be made.
- **The Helm chart does not set it.** Its replicas share no directory, and a Secret already holds the keys.

## Considered and left out

- **A command that prints a filled-in `.env`.** It is one more step before the first start, and running it twice
  overwrites the key.
- **The key in the database.** A dump would then carry the key that opens it.
- **A variable for the directory of keys alone** (`SPHERICON_KEYS_DIR`). Replaced before any release carried it: the
  uploaded pictures and the migrations at start need a directory too, and one setting names it for all.
- **A fixed default key.** Everyone would know it, and it could never be taken back.
