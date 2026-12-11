# re-finance-scanner

A Go program that scans company job boards for new grad real estate finance roles in 12 US metros and publishes the list to GitHub Pages. Scans run every 15 minutes through a GitHub Actions workflow in a public repo, dispatched by an external cron. It is a sibling of job-scanner (new grad mechanical roles) and shares its engine; only `filter.go`, the Workday fetcher and the docs differ.

- Live page: https://mguerra5.github.io/re-finance-scanner/
- Repo: https://github.com/mguerra5/re-finance-scanner

## Before changing a feature

Read its design note in `design/` first. Each one explains why the code works the way it does and what was already tried and dropped.

| Feature | Note |
|---|---|
| Job sources, ATS fetchers, `sources.json` | `design/sources.md` |
| Finding new companies | `design/discovery.md` |
| Goroutines, rate limits, retries | `design/rate-limits.md` |
| Which roles count | `design/filtering.md` |
| Metros and location parsing | `design/locations.md` |
| Posting dates | `design/dates.md` |
| ntfy notifications | `design/notifications.md` |
| State files and the page | `design/state-and-page.md` |
| Actions schedule | `design/scheduling.md` |

When a change alters a design choice, update its note in the same commit.

## Layout

| Path | What |
|---|---|
| `main.go` | run loop: fan out sources, filter, dedupe, notify, write state |
| `fetch.go` | HTTP client, per-host limiters, retries |
| `sources.go` | Greenhouse, Lever, Ashby, Workday, iCIMS fetchers |
| `sources_more.go` | SmartRecruiters, Workable, Recruitee, BambooHR, Breezy, Apple, and the shared two-stage helper |
| `filter.go` | role rules (`classify`) |
| `metros.go` | metro and location matching |
| `filter_test.go` | table tests for roles and locations |
| `sources_test.go` | Workday sort-order check |
| `sources.json` | companies to poll |
| `docs/` | the Pages site (`index.html`, bot-written `jobs.json`); everything here is public |
| `state/seen.json` | bot-written state |
| `design/` | feature design notes |

## Commands

```sh
go vet ./... && go test ./...
```

**Never run the scanner in the repo itself.** A local run rewrites `state/seen.json` and `docs/jobs.json`, which the live workflow owns. Test in a scratch copy:

```sh
S=$(mktemp -d) && cp -R *.go go.mod sources.json docs state "$S"/ && (cd "$S" && go run .)
```

Then check `$S/docs/status.json` for source errors and `$S/docs/jobs.json` for results. Run `git pull` first so the copy has the bot's latest state.

Trigger a live run with `gh workflow run scan.yml -R mguerra5/re-finance-scanner` and watch it with `gh run watch`.

## Working rules

- **Never commit or push until the user has reviewed and said to.** Show what changed and ask.
- Ask before design choices that change behavior the user sees (which roles count, regions, notifications).
- Code comments are rare and short, plain lowercase phrases with no ending punctuation.
- Standard library only so far; small dependencies are allowed if they clearly simplify code.

## Privacy

The repo and page are public.

- No personal names, contact details or other identifying information about the person this is for, in code, docs, commit messages or the page.
- The ntfy topic is a secret (`NTFY_TOPIC` repo secret). Never write it into any file or commit.

## Gotchas

- **Bump `filterVersion` in `main.go`** whenever `filter.go` or `metros.go` changes behavior, or cached Workday and two-stage decisions keep the old result.
- **Workday rate-limits bursts.** All tenants share one limiter. Don't probe many Workday URLs in parallel; find real site URLs by web search and verify one at a time with a few seconds between requests.
- **Add a test case for every real posting or location the filters got wrong** before fixing the regex.
- **Overfiltering is as real as underfiltering.** When tightening a rule, audit what it rejects across all in-region postings.
- **Scans run every 15 minutes** via cron-job.org calling `workflow_dispatch`, not a `schedule:` in the workflow; see `design/scheduling.md`. Workday reads only the last two days of postings.
- **Only explicit new grad roles count.** The user stressed this; don't loosen the new grad requirement without asking.
- `docs/status.json` is deployed but gitignored on purpose.
