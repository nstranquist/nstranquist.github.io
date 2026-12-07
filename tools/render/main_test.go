package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var requiredIDs = []string{
	"product.docs-puller",
	"product.nicos-catalog",
	"product.openbook",
	"product.agent-ops",
	"product.nicos-hidden-menubar",
	"product.nicos-slot-dock",
	"product.jobkit",
	"product.session-pressure",
}

// forbidden tokens never appear on the site. Since 2026-11-03 the site
// carries the career history (named employers, dates, and the claim-gated
// Bayer numbers) from the nicos-resume career export, by Nico's decision.
// Noise stays banned on every public surface.
var forbidden = []string{
	"noise", "Noise", "getnoise.com", "EduRAIN",
	"SmartSpectra", "smartspectra", "nvault", "pw-harness", "Garrid",
	"farm-game", "runescape-sim", "MemeBattle", "sol-surfer", "idle-time",
	"3,400+", "$50M", "nicostranquist.com", "616-1916", "@gmail.com",
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "catalog.yaml")); err != nil {
		t.Fatalf("catalog.yaml not found from %s: %v", wd, err)
	}
	return root
}

func loadTestCatalog(t *testing.T) Catalog {
	t.Helper()
	cat, err := loadCatalog(filepath.Join(repoRoot(t), "catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func TestFeaturedOrder(t *testing.T) {
	cat := loadTestCatalog(t)
	if len(cat.Featured) != len(requiredIDs) {
		t.Fatalf("featured count %d, want %d", len(cat.Featured), len(requiredIDs))
	}
	for i, id := range requiredIDs {
		if cat.Featured[i].ID != id {
			t.Errorf("featured[%d]=%s, want %s", i, cat.Featured[i].ID, id)
		}
	}
}

func TestIndexIsASiteNotAGreeting(t *testing.T) {
	html := renderIndex(loadTestCatalog(t))
	if !strings.Contains(html, `<link rel="stylesheet" href="site.css">`) {
		t.Fatal("index must be a real HTML site")
	}
	if strings.Contains(html, "Hi, I'm") || strings.Contains(html, "material-ui") {
		t.Fatal("index still looks like the 2019 leftover")
	}
	if !strings.Contains(html, "public BM25 sample") {
		t.Fatal("docs-puller sample wording missing")
	}
	if !strings.Contains(html, "docs-puller/releases/tag/v0.8.2") {
		t.Fatal("docs-puller release must match the live formal tag")
	}
	if !strings.Contains(html, "https://docs-puller-demo.nstranquist.workers.dev") {
		t.Fatal("docs-puller live demo must be linked")
	}
	if !strings.Contains(html, "session-pressure/releases/tag/v0.7.2") {
		t.Fatal("selected work must include SessionPressure v0.7.2")
	}
	if !strings.Contains(html, "snapref/tree/v0.3.2") {
		t.Fatal("Also on GitHub must include SnapRef v0.3.2")
	}
	if !strings.Contains(html, `<link rel="me" href="https://nicostran.com/">`) {
		t.Fatal("index must include rel=me link to nicostran.com")
	}
	if !strings.Contains(html, `href="https://nicostran.com"`) || !strings.Contains(html, `rel="noopener noreferrer me"`) {
		t.Fatal("index must cross-link nicostran.com with rel=me")
	}
	if strings.Contains(renderRobots(loadTestCatalog(t)), "Sitemap: https://nstranquist.github.io/") {
		t.Fatal("robots.txt must not point Sitemap at the HTML homepage")
	}
	if !strings.Contains(html, "keepawake/releases/tag/v0.1.3") {
		t.Fatal("Also on GitHub must include keepawake v0.1.3")
	}
	if !strings.Contains(html, "nicos-slot-dock/releases/tag/v0.3.7") {
		t.Fatal("selected work must include Nicos Slot Dock v0.3.7")
	}
	if !strings.Contains(html, "id=\"also-public\"") {
		t.Fatal("index must include the Also on GitHub section")
	}
	for _, needle := range []string{"wip-commit", "snapref", "nstranquist/ngtm", "nicos-flag-eval", "nicos-window-switcher"} {
		if !strings.Contains(html, needle) {
			t.Errorf("Also public missing %s", needle)
		}
	}
	if strings.Contains(html, "hearthlight") {
		t.Fatal("hearthlight is not on this public catalog")
	}
	if !strings.Contains(html, "example data only") {
		t.Fatal("jobkit example-data boundary missing")
	}
	if strings.Contains(html, `id="glossary"`) {
		t.Fatal("index must not render a standalone glossary section")
	}
	if !strings.Contains(html, "BM25") {
		t.Fatal("index must define BM25")
	}
	for _, phrase := range []string{
		"inspectable extract",
		"claim boundary",
		"public extracts",
		"AI infrastructure",
		"public extract",
		"stand behind",
		"proof, not posture",
		"unproven claims",
		"fail-closed",
		"missing tags stay visible",
	} {
		if strings.Contains(strings.ToLower(html), phrase) {
			t.Errorf("index still uses factory phrasing %q", phrase)
		}
	}
	for _, p := range loadTestCatalog(t).Featured {
		if !strings.Contains(html, p.URL) || !strings.Contains(html, p.ProofURL) {
			t.Errorf("missing proof for %s", p.ID)
		}
	}
	for _, bad := range forbidden {
		if strings.Contains(html, bad) {
			t.Errorf("forbidden token %q", bad)
		}
	}
}

func TestRenderCheck(t *testing.T) {
	root := t.TempDir()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "catalog.yaml"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(root, false); err != nil {
		t.Fatal(err)
	}
	if err := run(root, true); err != nil {
		t.Fatal(err)
	}
}

func TestHrefSplitsOutboundAndSameSite(t *testing.T) {
	out := href("https://github.com/nstranquist/docs-puller", "proof")
	if !strings.Contains(out, `target="_blank"`) || !strings.Contains(out, `rel="noopener noreferrer"`) {
		t.Fatalf("outbound href missing new-tab contract: %s", out)
	}
	if !strings.Contains(out, `class="proof"`) {
		t.Fatalf("class not forwarded: %s", out)
	}
	same := href("#catalog", "")
	if strings.Contains(same, `target="_blank"`) {
		t.Fatalf("in-page hash must stay same-tab: %s", same)
	}
	home := href("./", "brand")
	if strings.Contains(home, `target="_blank"`) {
		t.Fatalf("home link must stay same-tab: %s", home)
	}
}

func TestAggregateArrivalMarkupUsesOnlyTypedPublicValues(t *testing.T) {
	home := renderIndex(loadTestCatalog(t))
	for _, want := range []string{
		`data-arrival-event="github_profile" data-arrival-surface="nav"`,
		`data-arrival-event="linkedin_profile" data-arrival-surface="footer"`,
		`data-arrival-event="product_source" data-arrival-surface="catalog" data-arrival-product="product.docs-puller"`,
		`data-arrival-event="product_proof" data-arrival-surface="catalog" data-arrival-product="product.docs-puller"`,
		`data-arrival-event="product_demo" data-arrival-surface="catalog" data-arrival-product="product.docs-puller"`,
		`data-arrival-event="product_source" data-arrival-surface="also-public" data-arrival-product="product.wip-commit"`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("rendered page is missing typed aggregate-arrival markup %q", want)
		}
	}
	for _, forbidden := range []string{"visitor-id", "fingerprint", "user-agent", "data-arrival-referrer"} {
		if strings.Contains(strings.ToLower(home), forbidden) {
			t.Errorf("rendered page contains privacy-unsafe field %q", forbidden)
		}
	}
}

func TestAggregateArrivalScriptHonorsPrivacySignals(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "site.js"))
	if err != nil {
		t.Fatal(err)
	}
	script := string(body)
	for _, want := range []string{
		"navigator.globalPrivacyControl === true",
		"navigator.webdriver === true",
		`doNotTrack === "1"`,
		`credentials: "omit"`,
		`referrerPolicy: "no-referrer"`,
		"profile-arrivals.nstranquist.workers.dev/e",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("site.js is missing aggregate-arrival contract %q", want)
		}
	}
}

func TestRenderedPagesLinkContract(t *testing.T) {
	cat := loadTestCatalog(t)
	home := renderIndex(cat)
	missing := render404(cat)
	assertLinkContract(t, "index", home)
	assertLinkContract(t, "404", missing)
	anchors := parseAnchors(home)
	for _, p := range append(append([]Product{}, cat.Featured...), cat.AlsoPublic...) {
		if !hasAnchorHref(anchors, p.URL) {
			t.Errorf("index missing new-tab product link for %s", p.ID)
		}
		if !hasAnchorHref(anchors, p.ProofURL) {
			t.Errorf("index missing new-tab proof link for %s", p.ID)
		}
	}
	if strings.Contains(missing, `href="#catalog"`) || strings.Contains(missing, `href="#work"`) || strings.Contains(missing, `href="#approach"`) || strings.Contains(missing, `href="#glossary"`) {
		t.Fatal("404 must not use bare hash nav to missing sections")
	}
	if !strings.Contains(missing, `href="./#catalog"`) || !strings.Contains(missing, `href="./#approach"`) {
		t.Fatal("404 in-site nav should send visitors home to catalog and approach")
	}
	if strings.Contains(missing, `href="./#work"`) || strings.Contains(missing, `href="#work"`) {
		t.Fatal("404 must not use #work as a nav target")
	}
	if strings.Contains(missing, `href="./#glossary"`) || strings.Contains(missing, `href="#glossary"`) {
		t.Fatal("404 must not link to #glossary")
	}
	if strings.Contains(missing, `href="./" target="_blank"`) {
		t.Fatal("404 return/home must stay same-tab")
	}
	if cat.Identity.Intro != "" {
		for _, para := range splitParas(cat.Identity.Intro) {
			if !strings.Contains(home, para) {
				t.Fatal("index must render identity.intro")
			}
		}
	}
	if len(cat.Glossary) > 0 && !strings.Contains(home, cat.Glossary[0].Term) {
		t.Fatal("index must render glossary terms")
	}
	if !strings.Contains(home, `src="site.js"`) || !strings.Contains(home, `data-theme-toggle`) {
		t.Fatal("index must ship theme + section script")
	}
	first := cat.Featured[0]
	anchor := "#work-" + strings.TrimPrefix(first.ID, "product.")
	if !strings.Contains(home, `id="`+strings.TrimPrefix(anchor, "#")+`"`) {
		t.Fatal("catalog items must have stable in-page ids")
	}
	if strings.Contains(home, `href="`+anchor+`" target="_blank"`) {
		t.Fatal("in-page work hashes must stay same-tab")
	}
	if !strings.Contains(home, `data-accent="teal"`) {
		t.Fatal("catalog items must carry product accents")
	}
	if !strings.Contains(home, `href="#catalog"`) {
		t.Fatal("skip and See the work must go to #catalog")
	}
	if strings.Contains(home, `href="#work"`) {
		t.Fatal("home must not use #work as a section target")
	}
	if strings.Contains(home, `id="work"`) || strings.Contains(home, "Selected work") {
		t.Fatal("index must not render a standalone Selected work section")
	}
}

func hasAnchorHref(anchors []parsedAnchor, href string) bool {
	for _, anchor := range anchors {
		if anchor.href == href && anchor.target == "_blank" && strings.Contains(anchor.rel, "noopener") {
			return true
		}
	}
	return false
}

func TestCatalogRowsExpandInPlace(t *testing.T) {
	cat := loadTestCatalog(t)
	html := renderIndex(cat)
	if !strings.Contains(html, `aria-expanded="false"`) || !strings.Contains(html, `aria-controls="detail-docs-puller"`) {
		t.Fatal("catalog toggles must expose aria-expanded and aria-controls")
	}
	if !strings.Contains(html, `id="toggle-docs-puller"`) || !strings.Contains(html, `id="detail-docs-puller"`) {
		t.Fatal("docs-puller toggle and detail region ids missing")
	}
	if !strings.Contains(html, `id="work-docs-puller"`) {
		t.Fatal("docs-puller must keep a stable #work-docs-puller id")
	}
	first := cat.Featured[0]
	if first.Summary == "" || !strings.Contains(html, first.Summary) {
		t.Fatal("featured write-up text must be in the HTML without JS")
	}
	if !strings.Contains(html, `class="catalog-item"`) || !strings.Contains(html, `class="catalog-toggle"`) || !strings.Contains(html, `class="catalog-detail"`) {
		t.Fatal("catalog must render catalog-item, catalog-toggle, and catalog-detail")
	}
	if !strings.Contains(html, `class="chevron" aria-hidden="true"`) {
		t.Fatal("catalog toggle must include an aria-hidden chevron")
	}
	if !strings.Contains(html, `class="catalog-panel"`) || !strings.Contains(html, `class="catalog-reveal"`) {
		t.Fatal("open write-up must use a full-width panel with a reveal wrapper")
	}
	if !strings.Contains(html, "Open a name for the write-up") {
		t.Fatal("catalog caption missing")
	}
	if !strings.Contains(html, `<noscript><style>.catalog-detail[hidden]{display:block}`) {
		t.Fatal("no-JS users must still see write-ups via noscript")
	}
}

func TestCatalogStylesDoNotOverrideHidden(t *testing.T) {
	css, err := os.ReadFile(filepath.Join(repoRoot(t), "site.css"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(css)
	if strings.Contains(text, ".catalog-detail[hidden]") {
		t.Fatal("site.css must not override the hidden attribute; leftover gaps come from display:block on [hidden]")
	}
	if strings.Contains(text, ".work-card") || strings.Contains(text, ".work-list") {
		t.Fatal("dead work-card / work-list CSS must be gone")
	}
	if strings.Contains(text, "transition: all") {
		t.Fatal("site.css must not use transition: all")
	}
	if !strings.Contains(text, ".catalog-item:nth-child(odd)") {
		t.Fatal("zebra striping must use catalog-item:nth-child(odd)")
	}
	if strings.Contains(text, "nth-child(4n") {
		t.Fatal("4n zebra hack must be gone")
	}
}

func TestHowIShip(t *testing.T) {
	html := renderIndex(loadTestCatalog(t))
	if !strings.Contains(html, "<h2>How I ship</h2>") {
		t.Fatal("approach heading must be How I ship")
	}
	if strings.Contains(html, "On your computer") || strings.Contains(html, "Source and releases") {
		t.Fatal("old How I work headings must be gone")
	}
	if !strings.Contains(html, "I do not invent users or revenue") {
		t.Fatal("public-proof boundary missing from How I ship")
	}
	if strings.Contains(html, `class="approach-grid"`) || strings.Contains(html, `class="principle"`) {
		t.Fatal("How I ship must not use a 2-up principle card grid")
	}
	if !strings.Contains(html, `class="ship-line"`) {
		t.Fatal("How I ship must render compact ship-line rows")
	}
	if !strings.Contains(html, `<div class="section-head"><h2>How I ship</h2></div>`) {
		t.Fatal("How I ship title must sit in a section-head so it is not flush on Local/Public")
	}
}

func TestCatalogSortMarkup(t *testing.T) {
	html := renderIndex(loadTestCatalog(t))
	for _, needle := range []string{
		`type="button" class="sort"`,
		`data-sort="name"`,
		`data-sort="lane"`,
		`data-sort="stack"`,
		`data-sort="license"`,
		`data-sort="proof"`,
		`data-name=`,
		`data-lane=`,
		`data-stack=`,
		`data-license=`,
		`data-proof=`,
		`data-index="0"`,
	} {
		if !strings.Contains(html, needle) {
			t.Errorf("catalog sort markup missing %s", needle)
		}
	}
	if !strings.Contains(html, `data-sort="index"`) {
		t.Fatal("idx header should sort by original index")
	}
	first := loadTestCatalog(t).Featured[0]
	if !strings.Contains(html, `data-name="`+first.Name+`"`) || !strings.Contains(html, `data-proof="`+first.Proof+`"`) {
		t.Fatal("first catalog item must carry renderer sort data")
	}
	js, err := os.ReadFile(filepath.Join(repoRoot(t), "site.js"))
	if err != nil {
		t.Fatal(err)
	}
	script := string(js)
	if !strings.Contains(script, `data-sort`) || !strings.Contains(script, "insertBefore") {
		t.Fatal("site.js must implement catalog sort via data-sort and insertBefore")
	}
}

func TestStickyNavContractInStylesheet(t *testing.T) {
	css, err := os.ReadFile(filepath.Join(repoRoot(t), "site.css"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(css)
	if !strings.Contains(text, "position: sticky") || !strings.Contains(text, "top: 0") {
		t.Fatal("site.css must pin .site-header after scroll")
	}
	if !strings.Contains(text, "scroll-padding-top") {
		t.Fatal("site.css must offset in-page jumps so headings are not under the header")
	}
	if !strings.Contains(text, "scroll-margin-top") {
		t.Fatal("site.css must give catalog items scroll-margin so #work-* jumps clear the sticky header")
	}
	if !strings.Contains(text, "--header-h") {
		t.Fatal("header height token missing for scroll offset")
	}
}

func TestShippedPagesMatchRenderer(t *testing.T) {
	if err := run(repoRoot(t), true); err != nil {
		t.Fatal(err)
	}
}

type parsedAnchor struct {
	href, target, rel string
}

func assertLinkContract(t *testing.T, label, page string) {
	t.Helper()
	for _, a := range parseAnchors(page) {
		if a.href == "" {
			t.Errorf("%s: anchor missing href", label)
			continue
		}
		offsite := strings.HasPrefix(a.href, "http://") || strings.HasPrefix(a.href, "https://")
		if offsite {
			if a.target != "_blank" {
				t.Errorf("%s: %s must open in a new tab", label, a.href)
			}
			if !strings.Contains(a.rel, "noopener") {
				t.Errorf("%s: %s must include rel=noopener", label, a.href)
			}
			continue
		}
		if a.target == "_blank" {
			t.Errorf("%s: same-site %s must stay in this tab", label, a.href)
		}
	}
}

var anchorRe = regexp.MustCompile(`<a\s+([^>]+)>`)
var attrRe = regexp.MustCompile(`([A-Za-z0-9:-]+)="([^"]*)"`)

func parseAnchors(page string) []parsedAnchor {
	var out []parsedAnchor
	for _, m := range anchorRe.FindAllStringSubmatch(page, -1) {
		a := parsedAnchor{}
		for _, attr := range attrRe.FindAllStringSubmatch(m[1], -1) {
			switch attr[1] {
			case "href":
				a.href = attr[2]
			case "target":
				a.target = attr[2]
			case "rel":
				a.rel = attr[2]
			}
		}
		out = append(out, a)
	}
	return out
}

func writeFixtureResumeExport(t *testing.T, to string) *PublicResume {
	t.Helper()
	pdfBytes := []byte("%PDF-1.7\n% synthetic fixture\n")
	sum := sha256.Sum256(pdfBytes)
	export := PublicResume{
		SchemaVersion: 1,
		Source:        "nicos-resume",
		VariantID:     "catalog-platform-v1.8.0",
		Version:       "v2.0.2",
		PDF: PublicResumeFile{
			Path:   "Nicholas_Stranquist_Resume.pdf",
			SHA256: hex.EncodeToString(sum[:]),
			Bytes:  len(pdfBytes),
		},
		Name:     "Nicholas (Nico) Stranquist",
		Title:    "Senior Software Engineer",
		Location: "St. Louis, MO",
		Email:    "hello@nicostran.com",
		Summary:  "Senior Software Engineer focused on developer platforms and AI tools.",
		Experience: []PublicRole{
			{
				Company: "Bayer Crop Science",
				Title:   "Software Engineer",
				Start:   "Jan 2021",
				End:     "Mar 2026",
				Bullets: []string{"Built Bayer's Backstage developer portal for 1,000+ developers."},
			},
		},
		Education: []PublicEducation{
			{Institution: "University of Missouri-St. Louis", Degree: "B.S. Computer Science", End: "2021"},
		},
	}
	dir := filepath.Join(to, "assets", "resume")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, export.PDF.Path), pdfBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "resume.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadPublicResume(to, "assets/resume/resume.json")
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

// The Experience section is the career export, verbatim: every role, date,
// and bullet appears, and the site never authors career text itself.
func TestExperienceRendersTheCareerExportVerbatim(t *testing.T) {
	site := loadTestCatalog(t)
	site.Career = writeFixtureResumeExport(t, t.TempDir())
	html := renderIndex(site)
	if !strings.Contains(html, `id="experience"`) || !strings.Contains(html, `data-section="experience"`) {
		t.Fatal("index must render and link the Experience section when career export is loaded")
	}
	for _, role := range site.Career.Experience {
		for _, needle := range []string{role.Company, role.Title, role.Start + " – " + role.End} {
			if !strings.Contains(html, xml(needle)) {
				t.Errorf("experience missing %q", needle)
			}
		}
		for _, bullet := range role.Bullets {
			if !strings.Contains(html, "<li>"+xml(bullet)+"</li>") {
				t.Errorf("experience missing bullet %q", bullet)
			}
		}
	}
	enabled := true
	site.Features.ResumePDF = &enabled
	onHTML := renderIndex(site)
	if !strings.Contains(onHTML, "Resume "+site.Career.Version) {
		t.Error("experience must name the resume version it renders when resume_pdf is enabled")
	}
}

func TestResumeLinksFollowFeatureFlag(t *testing.T) {
	site := loadTestCatalog(t)
	site.Career = writeFixtureResumeExport(t, t.TempDir())
	enabled := true
	disabled := false

	site.Features.ResumePDF = &enabled
	onHome := renderIndex(site)
	on404 := render404(site)
	for _, needle := range []string{
		`href="` + site.Career.PDFHref + `" class="button" data-arrival-event="resume_pdf" data-arrival-surface="hero"`,
		`href="` + site.Career.PDFHref + `" data-arrival-event="resume_pdf" data-arrival-surface="experience"`,
		`href="/` + site.Career.PDFHref + `" data-arrival-event="resume_pdf" data-arrival-surface="footer"`,
		"Resume " + site.Career.Version,
	} {
		if !strings.Contains(onHome, needle) {
			t.Errorf("resume_pdf=true index missing %s", needle)
		}
	}
	if !strings.Contains(on404, `href="/`+site.Career.PDFHref+`"`) {
		t.Error("resume_pdf=true 404 missing footer resume link")
	}

	site.Features.ResumePDF = &disabled
	offHome := renderIndex(site)
	off404 := render404(site)
	for label, page := range map[string]string{"index": offHome, "404": off404} {
		if strings.Contains(page, site.Career.PDFHref) {
			t.Errorf("resume_pdf=false %s still links %s", label, site.Career.PDFHref)
		}
		if strings.Contains(page, `data-arrival-event="resume_pdf"`) {
			t.Errorf("resume_pdf=false %s still emits resume_pdf arrival tracking", label)
		}
		if strings.Contains(page, "Resume (PDF)") {
			t.Errorf("resume_pdf=false %s still renders Resume (PDF) label", label)
		}
	}
	if !strings.Contains(offHome, `<a href="#experience" class="button">Experience</a>`) {
		t.Error("resume_pdf=false hero with career data should promote Experience to the primary button")
	}

	// When resume export is removed while resume_pdf=false, omit Experience and promote See the work.
	site.Career = nil
	noCareerHome := renderIndex(site)
	if strings.Contains(noCareerHome, `id="experience"`) || strings.Contains(noCareerHome, `mailto:`) {
		t.Error("index without career export must omit Experience and personal mailto links")
	}
	if !strings.Contains(noCareerHome, `<a href="#catalog" class="button">See the work</a>`) {
		t.Error("index without career export should promote See the work to primary button")
	}
}

func TestSiteNeverCarriesAPhoneNumber(t *testing.T) {
	site := loadTestCatalog(t)
	for name, page := range map[string]string{"index": renderIndex(site), "404": render404(site)} {
		if match := sitePhonePattern.FindString(page); match != "" {
			t.Errorf("%s renders a phone number %q", name, match)
		}
	}
}

func TestCareerExportMustMatchItsPDF(t *testing.T) {
	root := t.TempDir()
	career := writeFixtureResumeExport(t, root)
	pdf := filepath.Join(root, "assets", "resume", career.PDF.Path)
	if err := os.WriteFile(pdf, []byte("%PDF-1.7 tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPublicResume(root, "assets/resume/resume.json"); err == nil || !strings.Contains(err.Error(), "does not match the career export") {
		t.Fatalf("error=%v, want a digest mismatch", err)
	}
}

func TestIdentityMustMatchTheCareerExport(t *testing.T) {
	root := t.TempDir()
	writeFixtureResumeExport(t, root)
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	withResume := strings.Replace(string(raw), "schema_version: 1\n", "schema_version: 1\nresume: assets/resume/resume.json\n", 1)
	renamed := strings.Replace(withResume, "name: Nicholas (Nico) Stranquist", "name: Someone Else", 1)
	if err := os.WriteFile(filepath.Join(root, "catalog.yaml"), []byte(renamed), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCatalog(filepath.Join(root, "catalog.yaml")); err == nil || !strings.Contains(err.Error(), "must match the career export") {
		t.Fatalf("error=%v, want an identity mismatch", err)
	}
}
