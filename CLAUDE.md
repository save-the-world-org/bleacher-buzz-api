# bleacher-buzz-api

The api of Bleacher Buzz, a youth rec-league team's clubhouse: one team's roster, with each child's allergies, medical
notes and emergency contacts; the snack sign-up board; and who may see which. Go and Gin, one replica, its data JSON
files on its own volume. It is the second repo of the Product `bleacher-buzz` in Infrared's organization
`save-the-world-org`, released with the web app ([save-the-world-org/bleacher-buzz](https://github.com/save-the-world-org/bleacher-buzz))
as one umbrella chart: the web app serves every page and proxies the browser's `/api/*` calls here, and nothing else
reaches the api.

- **Who sees what is decided here, never in the browser.**
  - Two shared passcodes buy a role: `PARENT_PASSCODE` a parent, `COACH_PASSCODE` a coach. `POST /api/login` sets
    the HttpOnly cookie `bb_code`; tools send `X-Passcode`. Both are compared in constant time.
  - A parent's roster has each child's `allergies` and `medicalConditions` stripped on the server, and a parent cannot
    `PUT /api/roster`; a parent can claim and clear snack slots.
  - Every snack response carries `safetyNotes`, the team's allergies with no names, for every role.
  - `admin` is the one role no passcode buys: Google sign-in (`oidc.go`) against the allowlist `ADMIN_EMAILS` and
    `ADMIN_DOMAINS`. A domain matches the ID token's `hd` claim, never the end of an address. An empty list admits
    nobody.
  - The passcodes gate a team's site and split its views; they are not per-person sign-in.
- **The data is two files in `DATA_DIR`,** `roster.json` (whole, as the coach saves it) and `snacks.json` (per slot,
  read-modify-write), each under its own lock and written atomically (temporary file, sync, rename). A missing file is
  empty data; a damaged one is an error, never empty data, so a save never replaces a team's roster with nothing.
  A volume with no `roster.json` at start gets the invented sample team (`internal/roster/sample.go`), once, unless
  `SAMPLE_ROSTER=off`; any file already there, even an empty one, is never replaced, and a coach's first save
  replaces the sample.
  The api checks `DATA_DIR` is writable before it serves. The allowlist is never on the volume: the app must not be able
  to change who may administer it.
- **It refuses to start on a bad configuration,** naming the variable and never a value
  (`cmd/bleacher-buzz-api`'s `loadConfig`).

  | Variable | Secret | |
  |---|---|---|
  | `DATA_DIR` | no | required: the api's volume, `/data` in an environment |
  | `PARENT_PASSCODE`, `COACH_PASSCODE` | yes | required, 8 characters or more, and different. There are no defaults: the code is public |
  | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `OAUTH_REDIRECT_URL`, `SESSION_SECRET` | yes | all four, or none: none leaves Google sign-in off |
  | `ADMIN_EMAILS`, `ADMIN_DOMAINS` | yes | the allowlist, separated by commas |
  | `SAMPLE_ROSTER` | no | `on` unless set: a volume with no roster starts with the invented sample team; `off` starts it empty |
  | `PORT` | no | 8080 unless set; the chart sets it |
  | `CORS_ALLOWED_ORIGIN` | no | only for a web app that calls the api directly (`NEXT_PUBLIC_API_URL`); never set in an environment |
  | `MEMORY_LIMIT` | no | the container's limit in bytes, from the chart: the runtime's soft limit is 90 percent of it |

- **Nothing in this repository is real.** It is public. No real child, family, coach, team, league, field, address,
  calendar or phone number: not in code, tests, docs or commit messages. Test data is invented, on `example.com`
  addresses and 555 numbers. A real roster lives only on an environment's volume, and reaches it only by a person's
  hand.
- **No Kubernetes client.** Infrared runs tenant pods without a service account token, so the data is on a volume and
  the api never asks the cluster for anything.
- **House conventions:**
  - Go: errors are wrapped with what was being done and never carry a secret or a passcode.
  - Run `make verify` before handing off.
  - Conventional commits, with no AI attribution of any kind.
  - Kubernetes commands name their context (`kubectl --context <cluster>`), never the current one.
- **Writing.** "Darkshift" with a capital D; "cofounder"; "open source" and "cloud native" with no hyphen. Names
  without abbreviations in prose: production, organization (identifiers keep their spelling).

The agent harness for this repo, its map, gate and logs (ADR 0019): @AGENTS.md
