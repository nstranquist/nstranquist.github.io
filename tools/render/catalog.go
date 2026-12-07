package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Catalog struct {
	SchemaVersion int             `yaml:"schema_version"`
	Identity      Identity        `yaml:"identity"`
	Featured      []Product       `yaml:"featured"`
	AlsoPublic    []Product       `yaml:"also_public"`
	Toolbox       []string        `yaml:"toolbox"`
	Principles    []Principle     `yaml:"principles"`
	Footnote      string          `yaml:"footnote"`
	Glossary      []GlossaryEntry `yaml:"glossary"`
	// Resume is the repository-relative path of the nicos-resume career
	// export. Career is loaded from it and is never authored here.
	Resume   string        `yaml:"resume"`
	Features Features      `yaml:"features"`
	Career   *PublicResume `yaml:"-"`
}

type Features struct {
	// ResumePDF controls whether Resume (PDF) links are rendered in the hero,
	// Experience header, and footer. Nil defaults to true.
	ResumePDF *bool `yaml:"resume_pdf"`
}

func (c Catalog) showResumePDF() bool {
	if c.Features.ResumePDF == nil {
		return true
	}
	return *c.Features.ResumePDF
}

type Identity struct {
	Name     string `yaml:"name"`
	Role     string `yaml:"role"`
	Location string `yaml:"location"`
	Thesis   string `yaml:"thesis"`
	// Availability is an optional one-line hiring signal shown above the name.
	Availability string `yaml:"availability"`
	Intro        string `yaml:"intro"`
	GitHub      string `yaml:"github"`
	LinkedIn    string `yaml:"linkedin"`
	Site        string `yaml:"site"`
	PrimarySite string `yaml:"primary_site"`
}

type GlossaryEntry struct {
	Term    string `yaml:"term"`
	Meaning string `yaml:"meaning"`
}

type Product struct {
	ID        string `yaml:"id"`
	Name      string `yaml:"name"`
	Repo      string `yaml:"repo"`
	URL       string `yaml:"url"`
	ProofURL  string `yaml:"proof_url"`
	License   string `yaml:"license"`
	Language  string `yaml:"language"`
	Lane      string `yaml:"lane"`
	Proof     string `yaml:"proof"`
	DemoURL   string `yaml:"demo_url"`
	DemoLabel string `yaml:"demo_label"`
	Summary   string `yaml:"summary"`
	Detail    string `yaml:"detail"`
	Metric    Metric `yaml:"metric"`
}

type Metric struct {
	Label string `yaml:"label"`
	Value string `yaml:"value"`
}

type Principle struct {
	Title string `yaml:"title"`
	Body  string `yaml:"body"`
}

func loadCatalog(path string) (Catalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, err
	}
	var cat Catalog
	if err := yaml.Unmarshal(raw, &cat); err != nil {
		return Catalog{}, err
	}
	if err := cat.validate(); err != nil {
		return Catalog{}, err
	}
	if strings.TrimSpace(cat.Resume) != "" {
		career, err := loadPublicResume(filepath.Dir(path), cat.Resume)
		if err != nil {
			return Catalog{}, err
		}
		if career.Name != cat.Identity.Name {
			return Catalog{}, fmt.Errorf("identity.name %q must match the career export name %q", cat.Identity.Name, career.Name)
		}
		cat.Career = career
	}
	return cat, nil
}

func (c Catalog) validate() error {
	if c.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schema_version %d", c.SchemaVersion)
	}
	if strings.TrimSpace(c.Identity.Name) == "" || strings.TrimSpace(c.Identity.Site) == "" {
		return fmt.Errorf("identity.name and identity.site are required")
	}
	if strings.TrimSpace(c.Identity.Intro) == "" {
		return fmt.Errorf("identity.intro is required")
	}
	if len(c.Featured) == 0 {
		return fmt.Errorf("featured catalog is empty")
	}
	if len(c.Glossary) == 0 {
		return fmt.Errorf("glossary is required")
	}
	if c.Identity.PrimarySite != "" && !strings.HasPrefix(c.Identity.PrimarySite, "https://") {
		return fmt.Errorf("identity.primary_site must be an https URL")
	}
	if c.showResumePDF() && strings.TrimSpace(c.Resume) == "" {
		return fmt.Errorf("resume (career export path) is required when features.resume_pdf is enabled")
	}
	seen := map[string]struct{}{}
	validate := func(label string, products []Product, requireRelease bool) error {
		for i, p := range products {
			if p.ID == "" || p.Name == "" || p.URL == "" {
				return fmt.Errorf("%s[%d] is missing required fields", label, i)
			}
			if !strings.HasPrefix(p.ID, "product.") {
				return fmt.Errorf("%s[%d].id %q must start with product.", label, i, p.ID)
			}
			if !strings.HasPrefix(p.URL, "https://github.com/nstranquist/") {
				return fmt.Errorf("%s[%d].url is not a public nstranquist GitHub URL", label, i)
			}
			if p.ProofURL == "" {
				return fmt.Errorf("%s[%d].proof_url is required", label, i)
			}
			okProof := strings.HasPrefix(p.ProofURL, p.URL+"/releases/tag/") ||
				strings.HasPrefix(p.ProofURL, p.URL+"/tree/") ||
				p.ProofURL == p.URL
			if requireRelease {
				okProof = strings.HasPrefix(p.ProofURL, p.URL+"/releases/tag/")
			}
			if !okProof {
				return fmt.Errorf("%s[%d].proof_url must stay on %s", label, i, p.URL)
			}
			if p.DemoURL != "" && !strings.HasPrefix(p.DemoURL, "https://") {
				return fmt.Errorf("%s[%d].demo_url must be an https URL", label, i)
			}
			if _, ok := seen[p.ID]; ok {
				return fmt.Errorf("duplicate product id %s", p.ID)
			}
			seen[p.ID] = struct{}{}
		}
		return nil
	}
	if err := validate("featured", c.Featured, true); err != nil {
		return err
	}
	return validate("also_public", c.AlsoPublic, false)
}
