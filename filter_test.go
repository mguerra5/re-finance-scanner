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
		{"CRE Associate I", "", true, ""},
	}
	for _, c := range cases {
		tags, ok := classify(c.title, c.desc)
		if ok != c.ok || (c.tag != "" && !slices.Contains(tags, c.tag)) {
			t.Errorf("classify(%q, %q) = %v %v, want ok=%v tag %q", c.title, c.desc, tags, ok, c.ok, c.tag)
		}
	}
}
