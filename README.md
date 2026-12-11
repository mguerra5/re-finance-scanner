# re-finance-scanner

Scans company job boards for new grad real estate finance roles (acquisitions, underwriting, asset management, capital markets, investment sales, development finance, valuation and research) in 12 US metros, and publishes the list to GitHub Pages. Scans run manually from GitHub Actions.

**Live list:** https://mguerra5.github.io/re-finance-scanner/

## Setup

1. Push this repo to a **public** GitHub repo.
2. **Settings → Pages → Source:** GitHub Actions.
3. **Notifications:** install the ntfy app (iOS / Android) and subscribe to a hard-to-guess topic, e.g. `re-jobs-<random-string>`. Anyone who knows the topic can read it, so treat it like a password.
4. **Settings → Secrets and variables → Actions**, add `NTFY_TOPIC`.
5. **Actions → scan → Run workflow.** The first run records existing jobs without notifying. After that it runs every 15 minutes.

The page lives at `https://<user>.github.io/<repo>/`.

## How matching works

Only explicit new grad roles are kept. A job must be in one of the metros in `metros.go`, have a real estate finance title (or a finance title with a real-estate-heavy description), and say it's for new grads (new grad, recent graduates, class of 2027, entry level, analyst program, Analyst I and similar). Senior, VP, manager, II+, specialist, intern and non-finance real estate titles (leasing, property management, brokerage sales, accounting) are dropped, and so is any posting that asks for 2+ years of experience. Details are in `design/filtering.md`.

Filters are the regexes in `filter.go`, with table tests in `filter_test.go` (`go test ./...`).

## Posting dates

Jobs are sorted newest posting first. Greenhouse, Lever, Ashby and iCIMS give a full timestamp. Workday only gives the day, so when a Workday job is first seen on its posting day, the time it was first seen (within about 15 minutes of posting) is used instead. All dates are stored in UTC.

## Rate limits

Every HTTP call runs in its own goroutine, but each host goes through a limiter in `fetch.go`. All Workday tenants share one limiter (3 in flight, 300ms between starts) because they sit behind the same edge; iCIMS and ntfy are throttled too. 429 and 5xx responses are retried with backoff, honoring `Retry-After`. A source that still fails keeps its last known jobs and shows its error at the bottom of the page.

## Adding companies

Add an entry to `sources.json`:

| ATS | Entry | Find the slug in |
|---|---|---|
| Greenhouse | `{"name": "X", "ats": "greenhouse", "slug": "x"}` | `boards.greenhouse.io/<slug>` |
| Lever | `{"name": "X", "ats": "lever", "slug": "x"}` | `jobs.lever.co/<slug>` |
| Ashby | `{"name": "X", "ats": "ashby", "slug": "x"}` | `jobs.ashbyhq.com/<slug>` |
| Workday | `{"name": "X", "ats": "workday", "host": "x.wd5.myworkdayjobs.com", "tenant": "x", "site": "Careers"}` | `<host>/en-US/<site>` |
| iCIMS | `{"name": "X", "ats": "icims", "host": "careers-x.icims.com"}` | the careers page's job search link |
| SmartRecruiters | `{"name": "X", "ats": "smartrecruiters", "slug": "X"}` | `jobs.smartrecruiters.com/<slug>` |
| Workable | `{"name": "X", "ats": "workable", "slug": "x"}` | `apply.workable.com/<slug>` |
| Recruitee | `{"name": "X", "ats": "recruitee", "slug": "x"}` | `<slug>.recruitee.com` |
| BambooHR | `{"name": "X", "ats": "bamboohr", "slug": "x"}` | `<slug>.bamboohr.com/careers` |
| Breezy | `{"name": "X", "ats": "breezy", "slug": "x"}` | `<slug>.breezy.hr` |
| Apple | `{"name": "Apple", "ats": "apple"}` | its own site, one entry only |

Run `go run .` locally to test. Source health is listed at the bottom of the page.
