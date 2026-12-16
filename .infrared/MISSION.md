# Mission: bleacher-buzz-api

**What this repo is, in two sentences.** The api of Bleacher Buzz, a youth rec-league team's clubhouse: one team's
roster with each child's allergies, medical notes and emergency contacts, the snack sign-up board, and who may see
which. It is the second repo of the Product `bleacher-buzz` in Infrared's organization `save-the-world-org`, released
with the web app as one umbrella chart, and keeps its data as JSON files on its own volume.

**What we are doing next.** The first release into `bleacher-buzz-rc`, behind Infrared sign-in, with the passcodes set
as the api's secret variables and no real roster loaded.

**How we know it worked.** `make verify` exits 0; in the environment, `/healthz` answers `ok`, and through the web app
a coach's passcode saves an invented roster that is still there after the api's pod restarts.

## The loop

Read `PROGRESS.md` → pick one change → run the gate → record what it showed →
append to `PROGRESS.md` → commit on a branch and open a pull request.
