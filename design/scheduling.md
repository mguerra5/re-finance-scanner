# Scheduling

## What it does

`.github/workflows/scan.yml` runs on `workflow_dispatch`. An external cron (cron-job.org) calls the dispatch API every 15 minutes with a fine-grained token limited to this repo (Actions read and write). Manual runs still work: Actions → scan → Run workflow, or `gh workflow run scan.yml -R <owner>/re-finance-scanner`. One job builds and runs the Go scanner (`go run .`), commits `docs/jobs.json` and `state/seen.json` if they changed, and deploys `docs/` to GitHub Pages. A `concurrency` group queues overlapping runs.

## Why an external trigger

In job-scanner, GitHub's `schedule:` cron fired rarely in a new repo, so the workflow has no `schedule:` and relies on cron-job.org. Adding both would double the runs. The token lives only in cron-job.org and expires; when scans stop, check it first.

## Effect on fetching

Scans started out manual and could be weeks apart, so Workday searched every open role. With runs every 15 minutes, Workday reads only postings from the last two days (see [sources.md](sources.md)). If the trigger stops for more than two days, Workday roles posted in the gap are missed unless a later edit bumps them back to the top.

## Other notes

- Public repo, so Actions minutes are free.
- The "Restore cache failed… go.sum" warning is harmless: the module has no dependencies.
