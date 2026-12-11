package main

import (
	"slices"
	"testing"
)

func TestMetros(t *testing.T) {
	cases := []struct {
		loc  string
		want []string
	}{
		{"Chicago, IL", []string{"Chicago"}},
		{"Naperville, Illinois", []string{"Chicago"}},
		{"US-IL-Niles", []string{"Chicago"}},
		{"Aurora, IL", []string{"Chicago"}},
		{"Aurora, CO", []string{"Denver"}},
		{"Peoria, Illinois", nil},
		{"Mossville, Illinois", nil},
		{"Warren, Michigan, United States of America", nil},
		{"Zeeland, MI", nil},
		{"South San Francisco, CA", []string{"Bay Area"}},
		{"San Francisco Bay Area, CA", []string{"Bay Area"}},
		{"Tampa Bay Area, FL", nil},
		{"Palo Alto, California, United States", []string{"Bay Area"}},
		{"Berkeley, CA", []string{"Bay Area"}},
		{"USA - Berkeley, MO", nil},
		{"Seattle/Bellevue Area, WA", []string{"Seattle"}},
		{"Kent, WA", []string{"Seattle"}},
		{"Kent, OH", nil},
		{"Hawthorne, CA", []string{"Los Angeles"}},
		{"El Segundo, California", []string{"Los Angeles"}},
		{"Lake Forest, CA", []string{"Los Angeles"}},
		{"Lake Forest, IL", []string{"Chicago"}},
		{"Carlsbad, CA", []string{"San Diego"}},
		{"Cambridge, MA", []string{"Boston"}},
		{"Cambridge, England", nil},
		{"Brooklyn, NY", []string{"New York"}},
		{"New York, NY", []string{"New York"}},
		{"New York, New York, United States", []string{"New York"}},
		{"Medina, New York", nil},
		{"Rochester, NY", nil},
		{"Austin, TX", []string{"Austin"}},
		{"Austin, MN", nil},
		{"Boulder, Colorado", []string{"Denver"}},
		{"Louisville, KY", nil},
		{"Portland, OR", []string{"Portland"}},
		{"Portland, ME", nil},
		{"Vancouver, WA", []string{"Portland"}},
		{"Vancouver, BC", nil},
		{"Washington, DC", []string{"Washington DC"}},
		{"Arlington, VA", []string{"Washington DC"}},
		{"Arlington, TX", nil},
		{"Seattle, Washington", []string{"Seattle"}},
		{"Lehi, UT", []string{"Salt Lake City"}},
		{"Salt Lake City, Utah", []string{"Salt Lake City"}},
		{"IL-Tel Aviv", nil},
		{"IN-Telangana-Hyderabad", nil},
		{"San Jose, Costa Rica", nil},
		{"Remote - US", nil},
	}
	for _, c := range cases {
		if got := metros([]string{c.loc}); !slices.Equal(got, c.want) {
			t.Errorf("metros(%q) = %v, want %v", c.loc, got, c.want)
		}
	}
}

func TestClassify(t *testing.T) {
	re := "Underwrite multifamily and industrial acquisitions, build cap rate and NOI models in Argus."
	cases := []struct {
		title, desc string
		ok          bool
		tag         string
	}{
		{"Real Estate Analyst, 2027 Analyst Program", "", true, "New grad"},
		{"Acquisitions Analyst", re + " Open to recent graduates.", true, "Acquisitions"},
		{"Acquisitions Analyst", re + " 2+ years of real estate experience.", false, ""},
		{"Acquisitions Analyst", re, false, ""},
		{"Real Estate Investment Analyst - New Grad", "", true, "New grad"},
		{"Asset Management Analyst", re + " Class of 2027 graduates.", true, "Asset management"},
		{"Investment Analyst", re + " Entry-level role for recent college graduates.", true, ""},
		{"Investment Analyst", "Cover public equities for our hedge fund. Entry-level.", false, ""},
		{"Capital Markets Analyst", "Equity capital markets at our bank. Recent graduates welcome.", false, ""},
		{"Business Development Associate", "Sell our SaaS product. Entry level.", false, ""},
		{"Senior Acquisitions Analyst", "", false, ""},
		{"Vice President, Real Estate Debt", "", false, ""},
		{"Real Estate Associate", re, false, ""},
		{"Real Estate Associate", re + " This role is for 2026 graduates.", true, ""},
		{"Leasing Agent - New Grad", re, false, ""},
		{"Property Manager", re + " Entry level.", false, ""},
		{"Real Estate Accountant, Entry Level", "", false, ""},
		{"Real Estate Analyst Intern", "", false, ""},
		{"Real Estate Analyst, Summer 2027", "", false, ""},
		{"Intellectual Property Analyst", "Entry level.", false, ""},
		{"Underwriter I, Commercial Real Estate", "", true, "Underwriting"},
		{"Real Estate Analyst", re + " Recent graduates. As a Senior Analyst you will lead deals.", false, ""},
		{"Real Estate Analyst", re + " Recent graduates. Extensive experience in CRE lending.", false, ""},
		{"Real Estate Analyst", re + " Recent graduates with 0-1 years of experience.", true, ""},
		{"Real Estate Investing, Pre-MBA Associate (2027 Program)", "", false, ""},
		{"Rotational Project Associate (Build-to-Rent & Multifamily)", re, false, ""},
		{"Junior Property Operations Associate", re, false, ""},
		{"Growth Strategy Analyst, Future Platforms | Housing", re + " Entry level.", false, ""},
		// truist R0121561, associate i is a level not a new grad signal and the posting wants 3 to 5 years
		{"CRE Associate I", re + " Minimum three (3), preferred five (5) years of related experience, preferably all in Commercial Real Estate Banking.", false, ""},
		{"CRE Associate I", "", false, ""},
		// houlihan lokey R3792, corporate valuation, mergers and acquisitions is not real estate acquisitions
		{"2027 Financial Analyst, Corporate Valuation Advisory Services, Complex Securities - Multiple Locations",
			"Houlihan Lokey provides solutions across mergers and acquisitions, capital solutions and financial restructuring. Industries include Real Estate, Lodging and Leisure.", false, ""},
		{"2027 Financial Analyst", "Supports real estate acquisitions and dispositions for our multifamily funds.", true, ""},
		{"CRE Associate I", re + " 0-2 years of experience in commercial real estate.", true, ""},
		{"Real Estate Associate 1", re + " Open to recent graduates.", true, ""},
		{"Real Estate Associate - Campus Hire", re + " 0-2 years of experience.", true, ""},
		{"Real Estate Analyst, New Grad 2027", re + " Minimum of 3 years preferred for lateral hires.", true, ""},
		// level numerals and junior still need the experience check
		{"Underwriter I, Commercial Real Estate", re + " Minimum of 3 years of commercial underwriting experience.", false, ""},
		{"Real Estate Analyst I", re + " 3+ years of real estate experience.", false, ""},
		{"Real Estate Analyst I", re + " 0-2 years of experience.", true, ""},
		{"Junior Real Estate Analyst", re + " At least 2 years of experience in acquisitions.", false, ""},
		{"Junior Real Estate Analyst", re, true, ""},
		// real postings that pass today
		{"Analyst, Real Estate Acquisitions (Self Storage)", re + " Bachelor's degree. 0-2 years relevant experience, preferably in either real estate, commercial real estate brokerage, or asset management.", true, "Acquisitions"},
		{"Financial Analyst, Capital Markets", re + " 0-2 years of financial analysis and modeling experience, Capital Markets and/or industrial experience.", true, "Capital markets"},
		{"Analyst", re + " This is an entry level position. Entry level (0-3 years) in commercial real estate.", true, ""},
	}
	for _, c := range cases {
		tags, ok := classify(c.title, c.desc)
		if ok != c.ok || (c.tag != "" && !slices.Contains(tags, c.tag)) {
			t.Errorf("classify(%q, %q) = %v %v, want ok=%v tag %q", c.title, c.desc, tags, ok, c.ok, c.tag)
		}
	}
}
