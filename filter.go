package main

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

// --- role ---

// icims and workday are searched with these keywords, every result page is read
var (
	icimsKeywords   = []string{"analyst", "real estate", "acquisitions"}
	workdaySearches = []string{"analyst", "real estate", "underwriter"}
)

var (
	// real estate terms that settle it on their own
	reTitleRe = regexp.MustCompile(`(?i)real estate|\bcre\b|\breits?\b|multifamily|propert(?:y|ies)|investment sales|` +
		`commercial lending|real assets|hospitality|single family rental`)
	// terms that are real estate only in context, like capital markets at a bank or business development
	reMaybeTitleRe = regexp.MustCompile(`(?i)acquisitions?|dispositions?|asset management|portfolio management|capital markets|` +
		`debt (?:&|and) equity|equity (?:&|and) debt|mortgage|development (?:analyst|associate|finance)|\bland\b|industrial|housing`)
	// finance role words, a real estate title still needs one of these
	financeRoleRe = regexp.MustCompile(`(?i)\banalyst|\bassociate|underwrit|valuation|apprais|investment|finance|financial|` +
		`credit|lending|capital|fund|portfolio|acquisitions|asset management|transaction|research`)
	// finance titles that count only when the description is about real estate
	genericFinanceRe = regexp.MustCompile(`(?i)financial analyst|finance analyst|investment analyst|investments analyst|` +
		`underwriter|underwriting analyst|credit analyst|valuation analyst|research analyst|fund analyst|` +
		`investment associate|analyst program|rotational|associate analyst|junior analyst|\banalyst\b`)
	// real estate words in a description, two different ones make it a real estate role
	reDescRe = regexp.MustCompile(`(?i)\b(real estate|commercial real estate|cre|multifamily|cap rate|noi|net operating income|` +
		`argus|rent roll|reits?|leasing|dispositions|acquisitions|properties|single family rental|industrial assets|` +
		`office assets|retail assets|hospitality|development pipeline|cmbs|bridge loans?|construction loans?)\b`)
	// corporate m&a, not real estate acquisitions
	mergersRe = regexp.MustCompile(`(?i)mergers,? (?:and|&) acquisitions`)
	// real estate jobs that aren't finance
	notFinanceRe = regexp.MustCompile(`(?i)\b(leasing (?:agent|consultant|specialist|professional)|property manager|` +
		`community manager|assistant manager|site manager|maintenance|technician|superintendent|porter|concierge|` +
		`construction|project manager|engineer|architect|designer|facilities|agent|broker|realtor|sales associate|` +
		`accountant|accounting|payroll|accounts (?:payable|receivable)|tax|audit|bookkeep|paralegal|attorney|counsel|legal|` +
		`administrative|admin|assistant|receptionist|coordinator|marketing|recruit|human resources|\bhr\b|` +
		`software|developer|data engineer|it support|loan officer|mortgage loan originator|processor|closer|teller|customer|` +
		`project|operations|growth)\b`)
	// seniority, internships and specialist titles are never a fit
	levelRe = regexp.MustCompile(`(?i)\b(senior|sr\.?|vice president|vp|svp|evp|avp|director|managing director|principal|` +
		`partner|head|chief|lead|manager|officer|executive|ii|iii|iv|2|3|4|experienced|specialist|expert|` +
		`intern|internship|co-?op|summer|fellow|intellectual property|pre-mba|post-mba|mba)\b`)
	seasonalRe = regexp.MustCompile(`(?i)(winter|spring|summer|fall)\s*'?(20)?\d\d`)
	// explicit new grad wording, the scanner requires one of these
	newGradTitleRe = regexp.MustCompile(`(?i)new grad|graduate|entry[- ]level|early career|campus|university|` +
		`analyst program|rotational|\b20(?:26|27)\b`)
	// level one and junior titles count as new grad but still face the experience check, associate i is not here
	juniorTitleRe = regexp.MustCompile(`(?i)\b(?:analyst|underwriter) (?:i|1)\b|junior|\bjr\.?\b`)
	newGradDescRe = regexp.MustCompile(`(?i)new grads?\b|new college grad|recent (?:college |university )?grad(?:uate)?s?|` +
		`class of 20(?:26|27)|graduat\w* (?:in |by |between )?(?:\w+ )?20(?:26|27)|20(?:26|27) (?:college |university )?grad|` +
		`entry[- ]level|early career|` +
		`\b0\s*(?:-|–|‑|to)\s*[12]\s*years|no (?:prior |previous )?(?:work |professional )?experience (?:is )?(?:required|necessary)|` +
		`analyst (?:training )?program|rotational program|campus recruit|university recruit|` +
		`(?:bachelor'?s|undergraduate) degree (?:expected|anticipated|to be completed)`)
	// every pattern captures the lowest years a requirement accepts, "n-year" adjectives like "two-year program" are skipped
	yearsRe = regexp.MustCompile(`(\d{1,2})\s*\+\s*years?` +
		`|(\d{1,2})\s*(?:-|–|‑|to)\s*\d{1,2}\s*\+?\s*years?` +
		`|(\d{1,2})\s+or\s+more\s+years?` +
		`|(\d{1,2})\s+years?\s+or\s+more` +
		`|(?:minimum|at least|min\.?)\s+(?:of\s+)?(\d{1,2})\s+years?` +
		`|(\d{1,2})\s+years?\W{0,2}\s+(?:of\s+)?[^.\n]{0,60}?experience`)
	numberWordRe = regexp.MustCompile(`\b(one|two|three|four|five|six|seven|eight|nine|ten)\b`)
	parenNumRe   = regexp.MustCompile(`(\d{1,2})\s*\(\d{1,2}\)`)
	// the posting describing its own role as senior, "learn from senior investment professionals" stays fine
	seniorRoleRe = regexp.MustCompile(`(?i:\b(?:as an?|seeking an?|looking for an?|hiring an?|join us as an?)\s+(?:senior|sr\.?|lead|vice president|vp)\b)` +
		`|(?:^|[.\n]\s*)The\s+(?:Senior|Sr\.?|Lead|Vice President|VP)(?:\s+[\w&/-]+){0,4}\s+(?:Analyst|Associate|Underwriter)\b`)
	seniorSignalRe = regexp.MustCompile(`(?i)\b(extensive|significant|substantial|proven|seasoned)\s+(hands-on\s+|industry\s+|professional\s+|transaction\s+)?(experience|track record)` +
		`|\bdeep\s+knowledge\b|\bdemonstrated (track record|history)`)
	// subfield tags for the page
	tagRes = []struct {
		tag string
		re  *regexp.Regexp
	}{
		{"Acquisitions", regexp.MustCompile(`(?i)acquisition|investment sales|dispositions?`)},
		{"Underwriting", regexp.MustCompile(`(?i)underwrit`)},
		{"Asset management", regexp.MustCompile(`(?i)asset management|portfolio management`)},
		{"Capital markets", regexp.MustCompile(`(?i)capital markets|debt|lending|credit|mortgage|cmbs`)},
		{"Development", regexp.MustCompile(`(?i)development`)},
		{"Valuation", regexp.MustCompile(`(?i)valuation|apprais`)},
		{"Research", regexp.MustCompile(`(?i)research`)},
	}
)

// classify returns tags and whether the role fits, only explicit new grad real estate finance roles pass
func classify(title, desc string) ([]string, bool) {
	if titleExcluded(title) || seasonalRe.MatchString(title) {
		return nil, false
	}
	inContext := (reMaybeTitleRe.MatchString(title) || genericFinanceRe.MatchString(title)) && reDescTerms(desc) >= 2
	if !reFinanceTitle(title) && !inContext {
		return nil, false
	}
	entryTitle := newGradTitleRe.MatchString(title)
	if !entryTitle && !juniorTitleRe.MatchString(title) && !newGradDescRe.MatchString(desc) {
		return nil, false
	}
	if !entryTitle && (requiredYears(desc) >= 2 || seniorRoleRe.MatchString(desc) || seniorSignalRe.MatchString(desc)) {
		return nil, false
	}
	tags := []string{"New grad"}
	for _, t := range tagRes {
		if t.re.MatchString(title) {
			tags = append(tags, t.tag)
		}
	}
	return tags, true
}

// reFinanceTitle is a real estate title with a finance role word, e.g. "Acquisitions Analyst"
func reFinanceTitle(title string) bool {
	return reTitleRe.MatchString(title) && financeRoleRe.MatchString(title)
}

// titleExcluded is true when the title alone rules the role out, so two stage sources skip the detail call
func titleExcluded(title string) bool {
	possible := reFinanceTitle(title) || reMaybeTitleRe.MatchString(title) || genericFinanceRe.MatchString(title)
	return !possible || levelRe.MatchString(title) || notFinanceRe.MatchString(title)
}

// reDescTerms counts distinct real estate terms in a description
func reDescTerms(desc string) int {
	seen := map[string]bool{}
	for _, m := range reDescRe.FindAllString(mergersRe.ReplaceAllString(strings.ToLower(desc), ""), -1) {
		seen[m] = true
	}
	return len(seen)
}

var numberWords = map[string]string{"one": "1", "two": "2", "three": "3", "four": "4", "five": "5",
	"six": "6", "seven": "7", "eight": "8", "nine": "9", "ten": "10"}

// requiredYears returns the highest minimum across all experience requirements, -1 if none
func requiredYears(desc string) int {
	d := numberWordRe.ReplaceAllStringFunc(strings.ToLower(desc), func(w string) string { return numberWords[w] })
	d = parenNumRe.ReplaceAllString(d, "$1")
	most := -1
	for _, m := range yearsRe.FindAllStringSubmatch(d, -1) {
		for _, g := range m[1:] {
			if n, err := strconv.Atoi(g); err == nil && n > most {
				most = n
			}
		}
	}
	return most
}

var (
	breakRe = regexp.MustCompile(`(?i)<(br|/p|/li|/h\d|/div)[^>]*>`)
	tagRe   = regexp.MustCompile(`<[^>]+>`)
)

func plain(s string) string {
	s = html.UnescapeString(s)
	s = breakRe.ReplaceAllString(s, "\n")
	return html.UnescapeString(tagRe.ReplaceAllString(s, " "))
}
