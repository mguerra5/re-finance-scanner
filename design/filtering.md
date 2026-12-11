# Role filtering

## Goal

New grad real estate finance roles: acquisitions, underwriting, asset management, capital markets and debt, investment sales, development finance, valuation and research at real estate firms, REITs, lenders and real estate investment groups. **Only new grad roles.** The user stressed this, so the filter requires explicit new grad wording and accepts missing some unlabeled entry roles as the trade-off.

## How `classify` decides (`filter.go`)

1. **Title exclusions** (`titleExcluded`):
   - The title must possibly be real estate finance at all (one of the three title patterns below), so two-stage sources skip detail calls for everything else.
   - `levelRe`: senior, VP and its variants, director, principal, partner, head, manager, officer, II+, experienced, specialist, intern, summer, co-op, fellow.
   - `notFinanceRe`: real estate jobs that aren't finance (leasing agent, property or community manager, maintenance, construction, broker and agent sales roles, accounting, tax, legal, admin, marketing, HR, software, loan officer and originator, processor).
   - `seasonalRe`: "Summer 2027" and similar.
2. **Real estate finance fit**, either:
   - `reTitleRe` (clear real estate terms: real estate, CRE, REIT, multifamily, property, investment sales, commercial lending, real assets, housing, hospitality) plus a finance role word (`financeRoleRe`: analyst, associate, underwriting, valuation, appraisal, investment, credit, lending, capital, fund, research and so on), or
   - `reMaybeTitleRe` (acquisitions, asset management, capital markets, debt and equity, mortgage, development analyst, land, industrial) or `genericFinanceRe` (financial analyst, investment analyst, underwriter, credit analyst, analyst program and so on), **and** a description with at least 2 distinct real estate terms (`reDescRe`: cap rate, NOI, Argus, rent roll, multifamily, REIT, CMBS and so on).
3. **New grad, required:** `newGradTitleRe` in the title (new grad, graduate, entry level, early career, campus, analyst program, rotational, 2026/2027), `juniorTitleRe` in the title ("Analyst I", "Underwriter I", junior, jr) or `newGradDescRe` in the description (recent graduates, class of 2027, graduating in 2027, entry level, 0-1/2 years, no experience required, analyst program, campus recruiting).
4. **Experience:** unless `newGradTitleRe` matches the title, drop the role if any requirement starts at 2+ years (`requiredYears`), the posting calls the role senior (`seniorRoleRe`), or it asks for extensive or proven experience (`seniorSignalRe`). Level one and junior titles go through this check too.

Tags: "New grad" plus a subfield from the title (Acquisitions, Underwriting, Asset management, Capital markets, Development, Valuation, Research).

## Why these choices

- **Explicit new grad wording is required.** Without it, "Acquisitions Analyst" roles that quietly want 2 years of experience slip through, and the user ranked precision on level above recall.
- **"Associate" needs that wording too.** In real estate private equity and investment banking, Associate is the post-analyst level (typically 2 to 4 years). Brokerage and REIT entry associates still pass when the posting says it's for new grads. "Associate I" is not a new grad signal: Truist's "CRE Associate I" is a relationship banker role asking for a minimum of 3, preferably 5, years.
- **Level one titles are a weak signal.** "Analyst I", "Underwriter I" and junior titles usually mean entry level but are a level in a ladder, not a promise, so they pass without description wording but are still dropped when the posting asks for 2+ years or senior experience. Only explicit wording (new grad, campus, 2027 and so on) skips the experience check.
- **Two tiers of title terms.** "Capital markets" at a bank, "business development" at a software company and "acquisitions" in corporate M&A aren't real estate, so those terms need real estate wording in the description.
- **"Mergers and acquisitions" isn't a real estate term.** Investment bank boilerplate ("solutions across mergers and acquisitions") plus a "Real Estate" industry list made Houlihan Lokey's corporate valuation analyst look like real estate, so that phrase is removed before counting description terms.
- **Non-finance real estate roles are excluded by title.** Real estate firms post many leasing, property management and brokerage sales jobs that look relevant by keyword.
- Years parsing, number words and the senior wording checks are carried over from job-scanner, where they were tuned against real postings.

## Changing filters

- Add a table case to `filter_test.go` for every real posting that was wrong, then fix the regex.
- Bump `filterVersion` in `main.go` so cached decisions for two-stage sources are redone.
- Audit what a tightened rule rejects across all in-region postings before trusting it.
