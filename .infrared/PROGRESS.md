# Progress

Append-only, newest last. Each entry: what was done, what was learned, what is next.

## 2026-12-15: the first commit

**Done.** The api as it starts on Infrared: the roster and snack routes and the passcode roles, with the data moved
from Kubernetes objects to JSON files in `DATA_DIR` (`internal/store`), the Kubernetes client removed, passcodes
required with no defaults, the passcode compared in constant time, the admin allowlist read from `ADMIN_EMAILS` and
`ADMIN_DOMAINS`, and an optional Google Calendar embed on the team (`calendarUrl`, checked to be one). Every test's data
is invented. The agent harness (template 0.4.1) and `make verify`.

**Learned.** Infrared runs tenant pods with no service account token, so an app that uses the cluster as its database
cannot run there: the generic chart's `storage` gives each environment a volume instead. A public repository needs
every default secret gone, since a default in public code is a published passcode.

**Next.** The Product's first release into `bleacher-buzz-rc`: the api's volume, `DATA_DIR`, its secret passcodes and
`/healthz` set for the environment, then an invented roster saved and read back through the web app.
