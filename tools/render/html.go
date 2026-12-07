package main

import (
	"fmt"
	"html"
	"strings"
)

// href emits an <a> opening tag. Off-site http(s) URLs open in a new tab
// with rel=noopener. Same-site targets (./, #…) stay in this tab.
func href(url string, class string) string {
	return trackedHref(url, class, "", "", "")
}

// trackedHref emits the reviewed aggregate-event vocabulary used by site.js.
// It never adds a visitor identifier or a free-form value to the page.
func trackedHref(url, class, event, surface, product string) string {
	attrs := `href="` + xml(url) + `"`
	if class != "" {
		attrs += ` class="` + xml(class) + `"`
	}
	if event != "" {
		attrs += ` data-arrival-event="` + xml(event) + `" data-arrival-surface="` + xml(surface) + `"`
		if product != "" {
			attrs += ` data-arrival-product="` + xml(product) + `"`
		}
	}
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		attrs += ` target="_blank" rel="noopener noreferrer"`
	}
	return "<a " + attrs + ">"
}

func renderIndex(cat Catalog) string {
	id := cat.Identity
	career := cat.Career
	hasExperience := career != nil
	var b strings.Builder
	b.WriteString(pageHead(id, id.Name, collapseWS(id.Thesis), id.Site+"/", "#catalog", "Skip to work"))
	b.WriteString(siteHeader(id, true, len(cat.AlsoPublic) > 0, hasExperience))
	b.WriteString("<main id=\"main\">\n")
	kicker := collapseWS(id.Availability)
	if kicker == "" {
		kicker = "Public GitHub work"
	}
	b.WriteString("<section class=\"hero wrap\">\n")
	fmt.Fprintf(&b, "<p class=\"kicker\"><span class=\"kicker-dot\" aria-hidden=\"true\"></span>%s</p>\n", xml(kicker))
	fmt.Fprintf(&b, "<h1>%s</h1>\n", xml(id.Name))
	fmt.Fprintf(&b, "<p class=\"lede\">%s, %s.</p>\n", xml(id.Role), xml(id.Location))
	for _, para := range splitParas(id.Intro) {
		fmt.Fprintf(&b, "<p class=\"thesis\">%s</p>\n", xml(para))
	}
	b.WriteString("<p class=\"hero-actions\">")
	if career != nil && cat.showResumePDF() {
		fmt.Fprintf(&b, "%sResume (PDF)</a>", trackedHref(career.PDFHref, "button", "resume_pdf", "hero", ""))
		b.WriteString(href("#experience", "text-link") + "Experience</a>")
		b.WriteString(href("#catalog", "text-link") + "See the work</a>")
	} else if career != nil {
		b.WriteString(href("#experience", "button") + "Experience</a>")
		b.WriteString(href("#catalog", "text-link") + "See the work</a>")
	} else {
		b.WriteString(href("#catalog", "button") + "See the work</a>")
	}
	if id.PrimarySite != "" {
		b.WriteString(primarySiteHref(id.PrimarySite, "text-link") + strings.TrimPrefix(id.PrimarySite, "https://") + "</a>")
	}
	if career != nil && career.Email != "" {
		b.WriteString(href("mailto:"+career.Email, "text-link") + "Email</a>")
	}
	b.WriteString("</p>\n</section>\n")

	if career != nil {
		b.WriteString(renderExperience(career, cat.showResumePDF()))
	}

	b.WriteString("<section class=\"section wrap\" id=\"catalog\">\n")
	b.WriteString("<div class=\"section-head\"><h2>Catalog</h2>")
	fmt.Fprintf(&b, "<p class=\"meta\">%d with GitHub releases</p></div>\n", len(cat.Featured))
	b.WriteString("<div class=\"catalog-board\">\n")
	b.WriteString("<p class=\"catalog-caption\">Open a name for the write-up. Versions open GitHub.</p>\n")
	b.WriteString("<div class=\"catalog-head\">")
	b.WriteString("<span class=\"idx\" aria-sort=\"none\"><button type=\"button\" class=\"sort\" data-sort=\"index\">#</button></span>")
	b.WriteString("<span aria-sort=\"none\"><button type=\"button\" class=\"sort\" data-sort=\"name\">Product</button></span>")
	b.WriteString("<span aria-sort=\"none\"><button type=\"button\" class=\"sort\" data-sort=\"lane\">Kind</button></span>")
	b.WriteString("<span aria-sort=\"none\"><button type=\"button\" class=\"sort\" data-sort=\"stack\">Stack</button></span>")
	b.WriteString("<span aria-sort=\"none\"><button type=\"button\" class=\"sort\" data-sort=\"license\">License</button></span>")
	b.WriteString("<span aria-sort=\"none\"><button type=\"button\" class=\"sort\" data-sort=\"proof\">Release</button></span>")
	b.WriteString("</div>\n")
	b.WriteString("<div class=\"catalog-list\">\n")
	for i, p := range cat.Featured {
		slug := strings.TrimPrefix(p.ID, "product.")
		wid := workID(p)
		detailID := "detail-" + slug
		toggleID := "toggle-" + slug
		fmt.Fprintf(&b, "<div class=\"catalog-item\" id=\"%s\" data-accent=\"%s\" data-name=\"%s\" data-lane=\"%s\" data-stack=\"%s\" data-license=\"%s\" data-proof=\"%s\" data-index=\"%d\">", xml(wid), xml(accentFor(p.ID)), xml(p.Name), xml(p.Lane), xml(p.Language), xml(p.License), xml(p.Proof), i)
		fmt.Fprintf(&b, "<button type=\"button\" class=\"catalog-toggle\" aria-expanded=\"false\" aria-controls=\"%s\" id=\"%s\">", xml(detailID), xml(toggleID))
		fmt.Fprintf(&b, "<span class=\"idx\">%02d</span>", i+1)
		fmt.Fprintf(&b, "<span class=\"product\"><span class=\"product-name\">%s</span><span class=\"product-id\">%s</span><span class=\"chevron\" aria-hidden=\"true\"></span></span>", xml(p.Name), xml(p.Repo))
		b.WriteString("<span class=\"item-meta\">")
		fmt.Fprintf(&b, "<span class=\"lane\">%s</span>", xml(p.Lane))
		fmt.Fprintf(&b, "<span class=\"stack\">%s</span>", xml(p.Language))
		fmt.Fprintf(&b, "<span class=\"license\">%s</span>", xml(p.License))
		b.WriteString("</span></button>")
		fmt.Fprintf(&b, "%s%s</a>", trackedHref(p.ProofURL, "proof", "product_proof", "catalog", p.ID), xml(p.Proof))
		fmt.Fprintf(&b, "<div class=\"catalog-detail\" id=\"%s\" role=\"region\" aria-labelledby=\"%s\" hidden>", xml(detailID), xml(toggleID))
		b.WriteString("<div class=\"catalog-reveal\"><div class=\"catalog-panel\">")
		if p.Summary != "" {
			fmt.Fprintf(&b, "<p class=\"work-summary\">%s</p>", xml(p.Summary))
		}
		fmt.Fprintf(&b, "<p>%s</p>", xml(collapseWS(p.Detail)))
		b.WriteString("<p class=\"work-meta\">")
		fmt.Fprintf(&b, "<span>%s</span><span>%s</span>", xml(p.Language), xml(p.License))
		if p.Metric.Value != "" {
			fmt.Fprintf(&b, "<span class=\"metric\">%s: %s</span>", xml(p.Metric.Label), xml(p.Metric.Value))
		}
		b.WriteString("</p>")
		if p.ID == "product.docs-puller" {
			for _, g := range cat.Glossary {
				fmt.Fprintf(&b, "<p class=\"work-term\">%s: %s</p>", xml(g.Term), xml(g.Meaning))
			}
		}
		b.WriteString("<p class=\"work-actions\">")
		fmt.Fprintf(&b, "%sSource</a>%sRelease %s</a>",
			trackedHref(p.URL, "", "product_source", "catalog", p.ID),
			trackedHref(p.ProofURL, "", "product_proof", "catalog", p.ID), xml(p.Proof))
		if p.DemoURL != "" {
			label := p.DemoLabel
			if label == "" {
				label = "Live demo"
			}
			fmt.Fprintf(&b, "%s%s</a>", trackedHref(p.DemoURL, "", "product_demo", "catalog", p.ID), xml(label))
		}
		b.WriteString("</p></div></div></div></div>\n")
	}
	note := collapseWS(cat.Footnote)
	if note == "" {
		note = "Source is on GitHub."
	}
	b.WriteString("</div>\n<p class=\"catalog-note\">" + xml(note) + "</p></div>\n</section>\n")

	if len(cat.AlsoPublic) > 0 {
		b.WriteString("<section class=\"section wrap\" id=\"also-public\">\n")
		b.WriteString("<div class=\"section-head\"><h2>Also on GitHub</h2><p class=\"meta\">Public source, including repos without a tag</p></div>\n")
		b.WriteString("<ul class=\"also-public\">\n")
		for _, p := range cat.AlsoPublic {
			fmt.Fprintf(&b, "<li><strong>%s%s</a></strong> — %s <span class=\"also-meta\">%s · %s · %s%s</a></span></li>\n",
				trackedHref(p.URL, "", "product_source", "also-public", p.ID), xml(p.Name), xml(collapseWS(p.Summary)),
				xml(p.Language), xml(p.License), trackedHref(p.ProofURL, "proof", "product_proof", "also-public", p.ID), xml(p.Proof))
		}
		b.WriteString("</ul>\n</section>\n")
	}

	b.WriteString("<section class=\"section wrap approach\" id=\"approach\">\n<div class=\"section-head\"><h2>How I ship</h2></div>\n<div class=\"ship-stack\">\n")
	for _, p := range cat.Principles {
		fmt.Fprintf(&b, "<div class=\"ship-line\"><h3>%s</h3><p>%s</p></div>\n", xml(p.Title), xml(p.Body))
	}
	b.WriteString("</div>\n</section>\n")

	b.WriteString("<section class=\"section wrap\" id=\"toolbox\">\n<div class=\"section-head\"><h2>Toolbox</h2></div>\n<div class=\"toolbox\">")
	for _, tool := range cat.Toolbox {
		fmt.Fprintf(&b, "<span class=\"chip\">%s</span>", xml(tool))
	}
	b.WriteString("</div>\n</section>\n")
	b.WriteString("</main>\n")
	b.WriteString(siteFooter(id, cat.Footnote, cat.Career, cat.showResumePDF()))
	b.WriteString("</body>\n</html>\n")
	return b.String()
}

// renderExperience renders the career export verbatim. The text is the
// claim-gated resume text, so the site never restates a number on its own.
func renderExperience(career *PublicResume, showResumePDF bool) string {
	var b strings.Builder
	b.WriteString("<section class=\"section wrap\" id=\"experience\">\n")
	if showResumePDF {
		fmt.Fprintf(&b, "<div class=\"section-head\"><h2>Experience</h2><p class=\"meta\">Resume %s · %sPDF</a></p></div>\n",
			xml(career.Version), trackedHref(career.PDFHref, "", "resume_pdf", "experience", ""))
	} else {
		b.WriteString("<div class=\"section-head\"><h2>Experience</h2></div>\n")
	}
	b.WriteString("<ol class=\"roles\">\n")
	for _, role := range career.Experience {
		b.WriteString("<li class=\"role\"><div class=\"role-head\">")
		fmt.Fprintf(&b, "<h3><span class=\"role-company\">%s</span> <span class=\"role-title\">%s</span></h3>", xml(role.Company), xml(role.Title))
		fmt.Fprintf(&b, "<p class=\"role-dates\">%s – %s</p></div>", xml(role.Start), xml(role.End))
		b.WriteString("<ul class=\"role-bullets\">")
		for _, bullet := range role.Bullets {
			fmt.Fprintf(&b, "<li>%s</li>", xml(bullet))
		}
		b.WriteString("</ul></li>\n")
	}
	b.WriteString("</ol>\n")
	for _, school := range career.Education {
		fmt.Fprintf(&b, "<p class=\"role-education\"><span class=\"role-company\">%s</span> · %s · %s</p>\n", xml(school.Institution), xml(school.Degree), xml(school.End))
	}
	b.WriteString("</section>\n")
	return b.String()
}

func render404(cat Catalog) string {
	id := cat.Identity
	var b strings.Builder
	b.WriteString(pageHead(id, "Page not found", "That address is not on this site.", id.Site+"/404.html", "./", "Skip to home"))
	b.WriteString(siteHeader(id, false, false, cat.Career != nil))
	b.WriteString("<main id=\"main\" class=\"missing wrap\">\n<h1>Page not found.</h1>\n")
	b.WriteString("<p>That page is not on this site. The home page lists the work.</p>\n")
	b.WriteString("<p class=\"chips\">" + href("./", "chip") + "Return home</a></p>\n</main>\n")
	b.WriteString(siteFooter(id, cat.Footnote, cat.Career, cat.showResumePDF()))
	b.WriteString("</body>\n</html>\n")
	return b.String()
}

func pageHead(id Identity, title, description, canonical, skip, skipLabel string) string {
	site := strings.TrimRight(id.Site, "/")
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("<meta name=\"color-scheme\" content=\"dark light\">\n")
	fmt.Fprintf(&b, "<title>%s</title>\n", xml(title))
	fmt.Fprintf(&b, "<meta name=\"description\" content=\"%s\">\n", xml(description))
	fmt.Fprintf(&b, "<link rel=\"canonical\" href=\"%s\">\n", xml(canonical))
	if id.PrimarySite != "" {
		fmt.Fprintf(&b, "<link rel=\"me\" href=\"%s/\">\n", xml(strings.TrimRight(id.PrimarySite, "/")))
	}
	fmt.Fprintf(&b, "<meta property=\"og:type\" content=\"website\">\n")
	fmt.Fprintf(&b, "<meta property=\"og:title\" content=\"%s\">\n", xml(title))
	fmt.Fprintf(&b, "<meta property=\"og:description\" content=\"%s\">\n", xml(description))
	fmt.Fprintf(&b, "<meta property=\"og:url\" content=\"%s\">\n", xml(canonical))
	fmt.Fprintf(&b, "<meta property=\"og:image\" content=\"%s/assets/og.png\">\n", xml(site))
	b.WriteString("<meta name=\"twitter:card\" content=\"summary_large_image\">\n")
	b.WriteString("<meta name=\"theme-color\" content=\"#10100f\">\n")
	b.WriteString("<link rel=\"icon\" href=\"assets/mark.svg\" type=\"image/svg+xml\">\n")
	b.WriteString("<link rel=\"stylesheet\" href=\"site.css\">\n")
	b.WriteString("<noscript><style>.catalog-detail[hidden]{display:block}.catalog-reveal{grid-template-rows:1fr}</style></noscript>\n")
	b.WriteString("<script src=\"site.js\" defer></script>\n")
	b.WriteString("</head>\n<body>\n")
	fmt.Fprintf(&b, "<a class=\"skip\" href=\"%s\">%s</a>\n", xml(skip), xml(skipLabel))
	return b.String()
}

func primarySiteHref(url, class string) string {
	attrs := `href="` + xml(url) + `"`
	if class != "" {
		attrs += ` class="` + xml(class) + `"`
	}
	attrs += ` target="_blank" rel="noopener noreferrer me"`
	return "<a " + attrs + ">"
}

func siteHeader(id Identity, onHome bool, alsoPublic bool, hasExperience bool) string {
	experience, catalog, also, approach := "#experience", "#catalog", "#also-public", "#approach"
	if !onHome {
		experience, catalog, also, approach = "./#experience", "./#catalog", "./#also-public", "./#approach"
	}
	var b strings.Builder
	b.WriteString("<header class=\"site-header\">\n<div class=\"wrap\">\n")
	b.WriteString(href("./", "brand") + markSVG() + "<span class=\"brand-name\">" + xml(id.Name) + "</span></a>\n")
	b.WriteString("<nav aria-label=\"Primary\">\n")
	if hasExperience {
		fmt.Fprintf(&b, "%s</a>\n", navItem(experience, "experience", "Experience"))
	}
	fmt.Fprintf(&b, "%s</a>\n", navItem(catalog, "catalog", "Catalog"))
	if alsoPublic {
		fmt.Fprintf(&b, "%s</a>\n", navItem(also, "also-public", "Also on GitHub"))
	}
	fmt.Fprintf(&b, "%s</a>\n", navItem(approach, "approach", "Approach"))
	if id.PrimarySite != "" {
		fmt.Fprintf(&b, "%s%s</a>\n", primarySiteHref(id.PrimarySite, ""), xml(strings.TrimPrefix(id.PrimarySite, "https://")))
	}
	fmt.Fprintf(&b, "%sGitHub</a>\n", trackedHref(id.GitHub, "", "github_profile", "nav", ""))
	b.WriteString("</nav>\n")
	b.WriteString("<button type=\"button\" class=\"theme-toggle\" data-theme-toggle aria-label=\"Color theme: System. Switch theme\">System</button>\n")
	b.WriteString("</div>\n</header>\n")
	return b.String()
}

func siteFooter(id Identity, note string, career *PublicResume, showResumePDF bool) string {
	if collapseWS(note) == "" {
		note = "Source is on GitHub."
	}
	links := ""
	if id.PrimarySite != "" {
		links += primarySiteHref(id.PrimarySite, "") + xml(strings.TrimPrefix(id.PrimarySite, "https://")) + "</a>"
	}
	links += trackedHref(id.GitHub, "", "github_profile", "footer", "") + "GitHub</a>" + trackedHref(id.LinkedIn, "", "linkedin_profile", "footer", "") + "LinkedIn</a>"
	if career != nil {
		if showResumePDF {
			// Root-absolute, so the link also works from 404.html at any depth.
			links += trackedHref("/"+career.PDFHref, "", "resume_pdf", "footer", "") + "Resume (PDF)</a>"
		}
		if career.Email != "" {
			links += href("mailto:"+career.Email, "") + "Email</a>"
		}
	}
	return "<footer class=\"site-footer\">\n<div class=\"wrap\">\n<div><p class=\"brand-name\">" + xml(id.Name) + "</p><p class=\"boundary\">" + xml(collapseWS(note)) + "</p></div>\n<div class=\"footer-links\">" + links + "</div>\n</div>\n</footer>\n"
}

func markSVG() string {
	return `<svg viewBox="0 0 79 79" role="img" aria-label="Catalog mark"><title>Catalog N</title><rect x="0" y="0" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="21" y="0" width="16" height="16" rx="3.5" fill="currentColor" opacity=".12"/><rect x="42" y="0" width="16" height="16" rx="3.5" fill="currentColor" opacity=".12"/><rect x="63" y="0" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="0" y="21" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="21" y="21" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="42" y="21" width="16" height="16" rx="3.5" fill="currentColor" opacity=".12"/><rect x="63" y="21" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="0" y="42" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="21" y="42" width="16" height="16" rx="3.5" fill="currentColor" opacity=".12"/><rect x="42" y="42" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="63" y="42" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="0" y="63" width="16" height="16" rx="3.5" fill="#5c7cff"/><rect x="21" y="63" width="16" height="16" rx="3.5" fill="currentColor" opacity=".12"/><rect x="42" y="63" width="16" height="16" rx="3.5" fill="currentColor" opacity=".12"/><rect x="63" y="63" width="16" height="16" rx="3.5" fill="#5c7cff"/></svg>`
}

func renderMark() string {
	cells := ""
	on := map[[2]int]bool{
		{0, 0}: true, {3, 0}: true,
		{0, 1}: true, {1, 1}: true, {3, 1}: true,
		{0, 2}: true, {2, 2}: true, {3, 2}: true,
		{0, 3}: true, {3, 3}: true,
	}
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			x, y := col*21, row*21
			if on[[2]int{col, row}] {
				cells += fmt.Sprintf(`<rect x="%d" y="%d" width="16" height="16" rx="3.5" fill="#5c7cff"/>`, x, y)
			} else {
				cells += fmt.Sprintf(`<rect x="%d" y="%d" width="16" height="16" rx="3.5" fill="#10100f"/>`, x, y)
			}
		}
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 79 79" role="img"><title>Catalog N</title>` + cells + `</svg>` + "\n"
}

func renderRobots(_ Catalog) string {
	return "User-agent: *\nAllow: /\n"
}

func navItem(url, section, label string) string {
	return fmt.Sprintf(`<a href="%s" data-section="%s">%s`, xml(url), xml(section), xml(label))
}

func workID(p Product) string {
	return "work-" + strings.TrimPrefix(p.ID, "product.")
}

func accentFor(id string) string {
	switch id {
	case "product.docs-puller":
		return "teal"
	case "product.nicos-catalog":
		return "cobalt"
	case "product.openbook":
		return "ember"
	case "product.agent-ops":
		return "mint"
	case "product.nicos-hidden-menubar":
		return "violet"
	case "product.nicos-slot-dock":
		return "steel"
	case "product.jobkit":
		return "gold"
	case "product.session-pressure":
		return "mint"
	case "product.keepawake":
		return "ember"
	default:
		return "cobalt"
	}
}

func xml(s string) string {
	return html.EscapeString(s)
}

func collapseWS(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func splitParas(s string) []string {
	var out []string
	for _, para := range strings.Split(s, "\n\n") {
		para = collapseWS(para)
		if para != "" {
			out = append(out, para)
		}
	}
	if len(out) == 0 && collapseWS(s) != "" {
		return []string{collapseWS(s)}
	}
	return out
}
