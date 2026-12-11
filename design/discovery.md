# Discovering companies

## What was done (December 2026, proof of concept)

1. **Public ATS lists.** Reused the job-scanner discovery set (about 21,400 Greenhouse, Lever, Ashby, SmartRecruiters, Recruitee, BambooHR and Breezy boards from [storesignalhq/ats-job-boards](https://github.com/storesignalhq/ats-job-boards), [signalfeed/jobs](https://github.com/signalfeed/jobs) and [datakit457/ats-company-slugs](https://github.com/datakit457/ats-company-slugs)). Each board's job list was fetched once and companies with a real estate finance title (any level) in a metro were kept. The scan was stopped at 19,619 boards; 33 companies matched, 30 kept after dropping staffing agencies.
2. **Workday by web search.** Searches like `site:myworkdayjobs.com "real estate" analyst acquisitions` and `site:myworkdayjobs.com real estate analyst program 2027` found the big real estate investors, REITs, brokers and lenders, verified one at a time 2.5 seconds apart: Blackstone (main and campus sites), Brookfield, Prologis, PGIM, JLL, Cushman & Wakefield, Greystar, Walker & Dunlop, Ares, Carlyle, Ventas, Invesco, Tishman Speyer, Morgan Stanley and Truist.

## Findings

- **Real estate firms mostly use Workday** or their own sites. The public ATS lists are tech-heavy: most of their 30 matches are tech, government or professional services employers with one property-related title, and the strict filter discards nearly all of their roles. Workday firms produce almost every real match.
- The first full scan with these 46 sources found 4 roles that pass, all from Workday firms.

## Not done yet

- Colliers (`colliers.wd3.myworkdayjobs.com`, site `Colliers-External-Career-Site`) returned 429 during verification; retry and add it.
- Not yet found or verified: CBRE, Newmark, Hines, Nuveen, KKR, Starwood, Related, BXP, Equity Residential, AvalonBay, Eastdil Secured, Berkadia, Heitman, Harrison Street and other Chicago and Bay Area firms. Search for each firm's careers page; many may use Workday, iCIMS or their own sites.
- The last ~1,800 boards of the public-list scan, and Workable.
- The discovery tool lives outside the repo; see job-scanner's `design/discovery.md` for how it works. Its title check here was `reFinanceTitle(t) && !notFinanceRe.MatchString(t)`.
