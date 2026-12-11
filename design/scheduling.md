# Scheduling

## What it does

`.github/workflows/scan.yml` runs only on `workflow_dispatch`: Actions → scan → Run workflow, or `gh workflow run scan.yml -R <owner>/re-finance-scanner`. One job builds and runs the Go scanner (`go run .`), commits `docs/jobs.json` and `state/seen.json` if they changed, and deploys `docs/` to GitHub Pages. A `concurrency` group queues overlapping runs.

## Why manual

The user asked for manual scans only. That also shapes Workday fetching: a run can come days or weeks after the last one, so Workday searches every open role instead of only the last two days (see [sources.md](sources.md)).

## Adding a schedule later

Add a `schedule:` cron to the workflow. In job-scanner, GitHub's scheduler fired rarely in a new repo, so an external trigger (cron-job.org calling the `workflow_dispatch` API with a fine-grained token limited to this repo) was the reliable option. If runs become frequent, consider switching Workday back to reading only recent postings, as job-scanner does.

## Other notes

- Public repo, so Actions minutes are free.
- The "Restore cache failed… go.sum" warning is harmless: the module has no dependencies.
