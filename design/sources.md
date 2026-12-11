# Job sources

## What it does

`sources.json` lists every company board the scanner polls. Each entry names an ATS (applicant tracking system) and how to address the company on it. `fetchSource` in `sources.go` dispatches on `ats` and returns `raw` postings (id, title, locations, url, posted date, description) for `main.go` to filter.

| ATS | Fetcher | Calls per company | Description comes from |
|---|---|---|---|
| Greenhouse | `greenhouse` | 1 (`?content=true`) | list response |
| Lever | `lever` | 1 | list response |
| Ashby | `ashby` | 1 | list response |
| Recruitee | `recruitee` | 1 | list response |
| Workday | `workday` | newest-first listing pages back two days (usually 1), or 3 keyword searches × up to 25 pages for tenants not in date order, then 1 per new candidate and 1 per Workday job on the page | detail call |
| iCIMS | `icims` | 3 keywords × 3 pages of HTML, then 1 per new candidate | JSON-LD on the job page |
| SmartRecruiters | `smartrecruiters` | list pages, then 1 per new candidate | detail call |
| Workable | `workable` | list pages, then 1 per new candidate | detail call |
| BambooHR | `bamboohr` | 1 list, then 1 per new candidate | detail call |
| Breezy | `breezy` | 1 list, then 1 per new candidate | JSON-LD on the job page |
| Apple (own site) | `apple` | newest-first search pages back two days (about 10), then 1 per new candidate and 1 per Apple job on the page | page data on the job page |

## Design choices

**Per-company feeds only.** None of these systems offers a cross-company search, so coverage is exactly the companies in `sources.json`. Growing coverage means adding entries (see [discovery.md](discovery.md)).

**Two-stage fetching for systems without descriptions in their lists.** `twoStage` in `sources_more.go` (and the same logic inline in `workday` and `icims`) pre-filters each listing on title (`titleExcluded`) and location (`metros`) before fetching details, reuses jobs already in `docs/jobs.json` (`fc.known`), and skips ids in the `rejected` set from state. That keeps steady-state runs cheap: details are fetched once per job, ever.

**Workday reads only the last two days.** The CXS endpoint is `POST https://{tenant}.{wdN}.myworkdayjobs.com/wday/cxs/{tenant}/{site}/jobs`. Scans run every 15 minutes, so `workday` lists the board with no search text and, when the first page is newest first (`newestFirst`), pages until it reaches postings older than `workdayMaxAge` (2 days, a margin for missed runs). Some tenants (Greystar, Cushman & Wakefield, Ares, Blackstone and others, 11 of 33) don't list in date order; for those it searches each term in `workdaySearches` ("analyst", "real estate", "underwriter", in `filter.go`), reads up to 500 results per term and keeps only recent postings, which is cheaper than reading a 2,000-job board. Jobs already on the page stay through the recheck below, so older roles found while scans were manual aren't lost. `titleExcluded` drops titles that can't be real estate finance before any detail call. Workday's `locationsText` can be "N Locations", which forces a detail fetch.

**Workday jobs already on the page are rechecked every run** (one detail call each). A 404 means the posting is gone and it drops off; any other error keeps it.

**Workday sites are found, not guessed.** Tenant, `wdN` and site name all vary. Guessing burns requests and triggered a 429 storm once. Find the real URL by searching the web for `site:myworkdayjobs.com "<company>"`, then verify with one request.

**Shure is iCIMS.** Its careers page links to `careers-shure.icims.com`. iCIMS has no JSON API, so `icims` parses `<li class="iCIMS_JobCardItem">` cards from the `in_iframe=1` search page.

**Ashby slugs can contain spaces** ("Merge Labs"), so the URL uses `url.PathEscape`.

**Errors keep old data.** If a source fails, `main.go` keeps that source's jobs from the previous `docs/jobs.json` and records the error in `docs/status.json`, so a flaky board never empties the page.

## Tried and dropped

- **Reading every keyword result on every Workday tenant.** Needed while scans were manual and weeks apart. At a 15 minute schedule it meant thousands of requests per run, so it's now only the fallback for tenants not in date order.

- **Adzuna API:** the free tier allows about 25 calls, far too few for 15-minute polling.
- **SimplifyJobs New-Grad-Positions list:** its "Hardware" category is almost all chips, electrical and software infrastructure. One mechanical-type role among 3,105 active listings.
- **The Muse API:** blocked by a Cloudflare challenge (HTTP 403) for scripted clients.
- **LinkedIn and Indeed:** block scrapers, and scraping is against their terms.
- **Google, Tesla, Meta:** custom career sites with no public API, not yet looked into the way Apple was.

## Adding a company

Add an entry to `sources.json` (formats are in the top-level README), run the scanner in a scratch copy (see CLAUDE.md) and check `docs/status.json` for errors.
