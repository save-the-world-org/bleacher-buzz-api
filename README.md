# bleacher-buzz-api

The api behind [Bleacher Buzz](https://github.com/save-the-world-org/bleacher-buzz), a youth rec-league team's
clubhouse: the roster a coach keeps, with each child's allergies, medical notes and emergency contacts; the snack
sign-up board parents share; and who may see which. Go and Gin, one replica, with its data as JSON files on its own
volume.

It runs on Infrared as the second repo of the Product `bleacher-buzz`: the web app serves every page and proxies the
browser's `/api/*` calls here, and both ship as one umbrella chart.

## Routes

| Route | Who | What |
|---|---|---|
| `GET /healthz` | anyone | `ok` |
| `POST /api/login` | anyone | `{"passcode": "..."}`: sets the role's cookie, answers `{"role": "parent"}` or `coach` |
| `POST /api/logout` | signed in | clears the passcode and admin cookies |
| `GET /api/me` | signed in | the role, whether Google sign-in is on, and an admin's address |
| `GET /api/roster` | signed in | the roster; a parent's has no allergies or medical notes |
| `PUT /api/roster` | coach, admin | replaces the roster, whole |
| `GET /api/snacks` | signed in | the snack board, with the team's nameless `safetyNotes` |
| `PUT /api/snacks/:date` | signed in | `{"family": "<a player on the roster>", "note": "..."}` takes the date's slot |
| `DELETE /api/snacks/:date` | signed in | opens the date's slot again |
| `GET /api/auth/login`, `/api/auth/callback` | anyone | Google sign-in for admins; 503 when it is off |

## On a workstation

```bash
make run    # :8080, data in .data/, passcodes devonly-parent and devonly-coach; the web app's npm run dev proxies here
make verify # the gate: build, vet, golangci-lint, tests, the harness, govulncheck
```

Use invented data only: `.data/` is ignored by git, and a real roster never belongs on a workstation. A `.data/` with
no roster starts with the invented sample team, as a new environment's volume does; `SAMPLE_ROSTER=off make run`
starts it empty.

## Configuration

`CLAUDE.md` lists every variable. In short: `DATA_DIR` and both passcodes are required, and there are no default
passcodes, since this code is public. Each environment sets its own as secret variables. Google sign-in for admins
stays off until all four of its variables are set.

## Deployment

Infrared builds the image with kpack from `project.toml`, and a deployment of the Product releases it with the web app.
In each environment, the api has a 1 GiB volume at `/data` (`DATA_DIR`), its secret variables, and `/healthz` as its
health check. It is reachable only inside the environment, at the Service the web app's `API_URL` names.
