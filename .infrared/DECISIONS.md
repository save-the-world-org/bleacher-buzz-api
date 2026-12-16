# Decisions

Newest first. Each with its why. A decision bigger than this repo belongs in the Product's own records.

## 2026-12-15: the data is JSON files on a volume

The roster and the snack board are `roster.json` and `snacks.json` in `DATA_DIR`, the volume Infrared mounts in each
environment, each under its own lock and written atomically. **Why:** Infrared runs tenant pods without a service
account token, so a store in Kubernetes objects cannot run there; the api is a single replica whose volume one pod
mounts at a time, so a lock in the process is enough, and a file per dataset keeps snack traffic off the roster.

## 2026-12-15: no default passcodes

`PARENT_PASSCODE` and `COACH_PASSCODE` are required, 8 characters or more and different, and the api refuses to start
without them. **Why:** the code is public, so a default is a published passcode to children's medical notes.

## 2026-12-15: the admin allowlist comes from secret variables

`ADMIN_EMAILS` and `ADMIN_DOMAINS`, read at start. **Why:** the api can write everything on its volume, and who may
administer the team must not be something the app can change about itself; the addresses are personal, so they are
secret variables, never values in git.

## 2026-12-15: the history starts at this repository's first commit

**Why:** the app's earlier, private history held personal details, and none of it may be public.
