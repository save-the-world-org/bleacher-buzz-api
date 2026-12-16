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

## 2026-12-16: the image builds (the Git buildpack and .git)

**Done.** The first build on Infrared failed in Paketo's Git buildpack (`git rev-parse HEAD`: not a git repository).
`project.toml` no longer excludes `.git/`, and `make descriptor`, part of `make verify`, fails if it ever does again.

**Learned.** kpack applies a descriptor's `exclude` by deleting files and keeping directories, so an excluded `.git/`
is an empty tree; the Go order's Git buildpack runs whenever `.git` exists, and an empty one fails it. A Node app may
exclude `.git/` (its order has no Git buildpack); a Go service keeps it, and go-build removes the whole source tree,
`.git` with it, from the image.

**Next.** The rebuild, then the release into `bleacher-buzz-rc` with the api's volume and passcodes.

## 2026-12-16: the newest of everything, for the security evidence

**Done.** Every module `go.mod` requires is at its newest release (`go get -u -t ./...`, then `go mod tidy`), among
them go-oidc v3.22.0, x/oauth2 v0.38.0, quic-go v0.66.0 and x/crypto v0.62.0; gin v1.12.0 already was. The go line is
1.27.0 and the toolchain go1.27.5, the newest Go, which the hosted plane's builder installs too (Paketo go 4.24.1,
go-dist 2.12.1). golangci-lint v2.16.0, govulncheck v1.11.0. `make verify` passes and govulncheck finds nothing. Syft
1.57.2 and Grype 0.122.1 find no vulnerability in the module set or in the binary built with `-trimpath` for
linux/amd64. Driven end to end with the web app: both roles, the parent's roster without medical notes, the snack notes.

**Learned.** What would still fail this image's verdict is outside the repo: the builder's run image, ubuntu-noble-run
0.0.162, has glibc 2.39-0ubuntu8.12, with a high CVE (CVE-2026-136270) fixed in 8.13, which upstream's 0.0.175
carries. The lifecycle's launcher (0.21.32, built with go1.27.5) is clean. Moving the builder is the platform's call.

**Next.** Rebase on `main`, push and open the pull request. The image's verdict can read safe only once the builder's
run image moves past 0.0.162.

## 2026-12-16: a new volume starts with an invented sample team

**Done.** At the owner's word before a demo ("need fake roster mock data"), a volume with no `roster.json` at start gets
the sample team (`internal/roster/sample.go`): the Green Rockets of the Buzzfield Rec League, U8 coed soccer, two
coaches and ten players, every name, address and number invented (example.com, (555) 010-01xx). `store.SeedRoster`
writes it once, before the api serves, and never over a file already there, even an empty one; `SAMPLE_ROSTER=off`
starts a volume empty, and any other value stops the api at start, naming the variable. A coach's first save replaces
the sample. Three allergies are short food names, which every family reads on the snack sheet without names; where an
EpiPen is, and the other notes, are medical notes, which only a coach or an admin sees. Tests: the seed on an empty
volume and its second run, a coach's roster and an empty file left alone, the setting's three values and its refusal,
and the sample itself (it validates; example.com addresses and (555) 010-01xx numbers; the app's two uniform sizes; no
number twice; no allergy naming a child).

**Learned.** Infrared's zones for this Product run on the saas zone cluster, under gVisor, where `kubectl
port-forward` cannot reach a pod: a zone is checked from inside its web pod (bash's `/dev/tcp` against nginx on
:8080), or in a browser signed in to Infrared.

**Next.** The release of this change through `bleacher-buzz-rc` and `bleacher-buzz-production` is the rehearsal of the
owner's live change; both volumes had no roster saved, so both should show the sample team.
