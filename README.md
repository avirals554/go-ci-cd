# go-ci-cd (mini-ci)

a tiny self-hosted CI server written in go. one file. you push to github, github pings this server, and the server pulls the latest code, builds it, and runs the tests. that's the whole thing.

---

## what is CI actually ?

CI (continuous integration) sounds big, but strip the branding away and it is just three commands running automatically every time the code changes:

```
git pull origin main
go build ./...
go test ./...
```

github actions, jenkins, circleci — all of them are fancy versions of this loop. this project is the loop with nothing else attached, so you can see the whole machine at once.

## how does it even know that i pushed ?

github has a feature called a **webhook**. you give github a URL, and every time something happens in your repo (like a push), github sends an HTTP POST to that URL. this server listens on port `8080` at `/webhook` and treats an incoming request as "the code changed, go check it."

so the full chain is:

```
you push → github → POST http://your-server:8080/webhook → git pull → go build → go test
```

## how do i run it ?

1. clone this repo, then `go mod tidy`
2. make a `.env` file next to `main.go` (it's gitignored, so it stays on your machine):
   ```
   REPO_PATH=/absolute/path/to/the/repo/you/want/to/watch
   ```
3. `go run main.go` — server is now listening on `:8080`
4. expose it to the internet (`ngrok http 8080` is fine for testing) and paste that URL + `/webhook` into your repo → settings → webhooks on github
5. push a commit and watch the terminal

## what do i see when it works ?

the pull, build, and test output printed straight in the terminal where the server is running. if the build or a test fails, it prints the error plus the output and stops right there — it doesn't pretend everything is fine and move on.

## what's coming next ? (roadmap)

the core loop works end to end — these are the upgrades planned on top of it:

- [ ] **webhook signature verification** — validate github's HMAC secret so only real github events can trigger a build
- [ ] **event filtering** — act only on `push` events using the `X-GitHub-Event` header (already being read in)
- [ ] **deploy step** — restart the built binary after tests pass, completing the CD half of CI/CD
- [ ] **build status reporting** — post pass/fail back to github so the commit shows a green tick
- [ ] **multi-repo + branch support** — move from a single `.env` path to a small config file

each of these maps to one concept inside production CI systems — the plan is to add them one at a time, the same way the core was built.

## why build this when github actions exists ?

because after writing this once, a github actions yaml stops being magic — every line of it maps to something in this one file. same reason you cook a dish once even though restaurants exist.
