# fake-forum

A never-authenticating forum login wall, written in Go using only the standard library.

It serves a realistic-looking forum login / registration / password-reset flow
(multi-language, templates + static CSS) that never actually authenticates
anyone: every login attempt fails with a plausible error.

## Build & run

```sh
go build -o fakeforum .
./fakeforum
```

Templates and static assets are embedded at build time.
