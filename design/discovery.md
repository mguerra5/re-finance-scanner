# Discovering companies

## What was done (December 2026, proof of concept)

1. **Public ATS lists.** Reused the job-scanner discovery set (about 21,400 Greenhouse, Lever, Ashby, SmartRecruiters, Recruitee, BambooHR and Breezy boards from [storesignalhq/ats-job-boards](https://github.com/storesignalhq/ats-job-boards), [signalfeed/jobs](https://github.com/signalfeed/jobs) and [datakit457/ats-company-slugs](https://github.com/datakit457/ats-company-slugs)). Each board's job list was fetched once and companies with a real estate finance title (any level) in a metro were kept. The scan was stopped at 19,619 boards; 33 companies matched, 30 kept after dropping staffing agencies.
2. **Workday by web search.** Searches like `site:myworkdayjobs.com "real estate" analyst acquisitions` and `site:myworkdayjobs.com real estate analyst program 2027` found the big real estate investors, REITs, brokers and lenders, verified one at a time 2.5 seconds apart: Blackstone (main and campus sites), Brookfield, Prologis, PGIM, JLL, Cushman & Wakefield, Greystar, Walker & Dunlop, Ares, Carlyle, Ventas, Invesco, Tishman Speyer, Morgan Stanley and Truist.

3. **Second round (December 2026).** Added 27 boards:
   - **Workday by web search:** Colliers, Berkadia, Nuveen (TIAA's `Search` site), Bridge Investment Group, Bain Capital, Altus Group, Houlihan Lokey (`Campus` and `Lateral` sites), Clarion Partners (Franklin Templeton's `Jobs-Clarion` site), Marcus & Millichap, Lument (ORIX's `lument` site), Greystone, Wells Fargo, KeyBank, AvalonBay, Bellwether Enterprise, and LaSalle (JLL's `lasallecareers` site).
   - **Greenhouse and Lever slugs, guessed or found with `site:job-boards.greenhouse.io` and `site:jobs.lever.co` searches:** RXR, Lincoln Property Company, Trepp, Prometheus Real Estate Group, KBRA, Northmarq, Pretium, Harrison Street, and Bellwether Asset Management.
   - **iCIMS:** Hines.

## Findings

- **Real estate firms mostly use Workday** or their own sites. The public ATS lists are tech-heavy: most of their 30 matches are tech, government or professional services employers with one property-related title, and the strict filter discards nearly all of their roles. Workday firms produce almost every real match.
- The first full scan with these 46 sources found 4 roles that pass, all from Workday firms.
- **Parent-company tenants hide real estate arms.** Nuveen sits under `tiaa`, Clarion under `franklintempleton`, Lument under `orix` and LaSalle under `jll`. Searching for the arm's name with `site:myworkdayjobs.com` finds the right site.
- **Guessing Greenhouse, Lever and Ashby slugs is cheap**, since those APIs don't rate-limit like Workday. Many name matches are other companies, though. `crescent`, `clarion`, `apollo`, `ladder`, `arbor` and `fundamental` were all unrelated firms, so check the titles before adding a board.
- **Some Workday tenants return 429 on the first request.** Colliers and Altus (both `wd3`) did. Waiting 10 to 20 seconds and retrying once worked.

## Not done yet

- Not yet found: CBRE (its own site at careers.cbre.com), Newmark, KKR, Starwood Capital, Related, BXP, Equity Residential, Eastdil Secured, Heitman, Kennedy Wilson, Starwood Property Trust and the office REITs. Web searches found no supported ATS for these; they likely use their own sites or Oracle or Taleo.
- Mill Creek Residential (`mcrtrust.wd1`, site `Mill_Creek_Careers` from a search result) returned 422; the real site name is unknown.
- The last ~1,800 boards of the public-list scan, and Workable.
- The discovery tool lives outside the repo; see job-scanner's `design/discovery.md` for how it works. Its title check here was `reFinanceTitle(t) && !notFinanceRe.MatchString(t)`.
