package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// PublicResume is the career export that nicos-resume writes with
// `resume-verify public-export` (`make public-export`). The site renders the
// Experience section from it and never edits it by hand, so the career story
// here is always the claim-gated resume story.
type PublicResume struct {
	SchemaVersion int                `json:"schema_version"`
	Source        string             `json:"source"`
	VariantID     string             `json:"variant_id"`
	Version       string             `json:"version"`
	PDF           PublicResumeFile   `json:"pdf"`
	Name          string             `json:"name"`
	Title         string             `json:"title"`
	Location      string             `json:"location"`
	Email         string             `json:"email"`
	Links         []PublicResumeLink `json:"links"`
	Summary       string             `json:"summary"`
	Experience    []PublicRole       `json:"experience"`
	Education     []PublicEducation  `json:"education"`

	// PDFHref is the site-relative URL of the PDF. It is derived, not read.
	PDFHref string `json:"-"`
}

type PublicResumeFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}

type PublicResumeLink struct {
	Label   string `json:"label"`
	URL     string `json:"url"`
	Display string `json:"display"`
}

type PublicRole struct {
	Company string   `json:"company"`
	Title   string   `json:"title"`
	Start   string   `json:"start"`
	End     string   `json:"end"`
	Bullets []string `json:"bullets"`
}

type PublicEducation struct {
	Institution string `json:"institution"`
	Degree      string `json:"degree"`
	End         string `json:"end"`
}

// sitePhonePattern matches North American phone numbers. The public site must
// never carry one, in the career export or in rendered HTML.
var sitePhonePattern = regexp.MustCompile(`(?:\+?1[\s.\-]?)?\(?\b\d{3}\)?[\s.\-]?\d{3}[\s.\-]?\d{4}\b`)

var safeBaseName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*\.pdf$`)

// loadPublicResume reads the career export at rel (relative to root) and
// verifies that the PDF beside it is the exact file the export describes.
func loadPublicResume(root, rel string) (*PublicResume, error) {
	if rel != path.Clean(rel) || strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, "..") {
		return nil, fmt.Errorf("resume path %q must be a clean repository-relative path", rel)
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, fmt.Errorf("read career export: %w", err)
	}
	if match := sitePhonePattern.Find(raw); match != nil {
		return nil, fmt.Errorf("career export %s contains a phone number %q", rel, match)
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	var resume PublicResume
	if err := decoder.Decode(&resume); err != nil {
		return nil, fmt.Errorf("parse career export %s: %w", rel, err)
	}
	if resume.SchemaVersion != 1 || resume.Source != "nicos-resume" {
		return nil, fmt.Errorf("career export %s must be nicos-resume schema 1", rel)
	}
	if strings.TrimSpace(resume.Name) == "" || strings.TrimSpace(resume.Version) == "" {
		return nil, fmt.Errorf("career export %s requires name and version", rel)
	}
	if len(resume.Experience) == 0 {
		return nil, fmt.Errorf("career export %s has no experience", rel)
	}
	for i, role := range resume.Experience {
		if role.Company == "" || role.Title == "" || role.Start == "" || role.End == "" || len(role.Bullets) == 0 {
			return nil, fmt.Errorf("career export %s experience[%d] is incomplete", rel, i)
		}
	}
	if !safeBaseName.MatchString(resume.PDF.Path) {
		return nil, fmt.Errorf("career export %s pdf.path %q must be a plain PDF file name", rel, resume.PDF.Path)
	}
	pdfRel := path.Join(path.Dir(rel), resume.PDF.Path)
	pdf, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pdfRel)))
	if err != nil {
		return nil, fmt.Errorf("read resume PDF: %w", err)
	}
	digest := sha256.Sum256(pdf)
	if got := hex.EncodeToString(digest[:]); got != resume.PDF.SHA256 || len(pdf) != resume.PDF.Bytes {
		return nil, fmt.Errorf("resume PDF %s (sha256 %s, %d bytes) does not match the career export (sha256 %s, %d bytes); rerun make public-export in nicos-resume", pdfRel, got, len(pdf), resume.PDF.SHA256, resume.PDF.Bytes)
	}
	resume.PDFHref = pdfRel
	return &resume, nil
}
