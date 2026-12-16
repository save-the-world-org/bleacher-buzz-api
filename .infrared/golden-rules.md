# Golden rules

Rules that cost something to learn. Each cites the thing that taught it, so a later reader can tell a scar from a
preference.

1. **Nothing real in the repository, not even in a test.** Fixtures are invented: `example.com` addresses, 555 numbers,
   made-up names. *(source: on 2026-12-15, before this repository was made, the app's earlier private code was found
   to hold real people's details in a test fixture.)*
2. **Missing required configuration fails fast and loud, never a silent fallback.** Name the variable, never the value.
   *(source: the app's first deployments in 2026; and on 2026-12-15, the default passcodes public code would have
   published.)*
3. **Success claims require evidence.** A test's output, a probe's answer, an image digest: never an exit code piped
   through `tail` or `grep`, and `set -o pipefail` in any pipeline whose failure matters. *(source: the app's first
   deployments in 2026.)*
4. **A pass on a workstation is not a pass in the environment.** Verify where it runs: the image kpack builds, the
   environment's volume and variables. *(source: the app's first deployments in 2026, and its first buildpack build,
   which ran no build script until `project.toml` asked for one.)*
5. **The web app's proxy forwards only the content type, the cookies and `x-forwarded-proto`.** A probe through it
   that relies on `X-Passcode` is 401 whatever the api does: test the way the browser does, with the cookie. *(source: the app's first
   deployments in 2026.)*
6. **Diagnose before restarting.** A crash that looks like a known failure may have another cause: read the pod's
   events and resources first. *(source: the app's first deployments in 2026.)*
7. **No Kubernetes credentials in the app.** Tenant pods run without a service account token; data goes on the
   volume. *(source: the move to Infrared, 2026-12-15.)*
