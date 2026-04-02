package domain

type SiteTemplate struct {
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	EmDashVersion   string   `json:"emdash_version"`
	TemplateVersion string   `json:"template_version"`
	PreviewImageURL string   `json:"preview_image_url,omitempty"`
	Features        []string `json:"features,omitempty"`
}

type ApprovedTemplateSpec struct {
	SiteTemplate
	SourceType  string
	ArtifactRef string
}

func ApprovedTemplateSpecs() []ApprovedTemplateSpec {
	return []ApprovedTemplateSpec{
		{
			SiteTemplate: SiteTemplate{
				Code:            "marketing",
				Name:            "Marketing",
				Description:     "Landing page for services and small businesses",
				EmDashVersion:   "0.1.x",
				TemplateVersion: "1.0.0",
				Features:        []string{"hero", "pricing", "faq", "contact"},
			},
			SourceType:  "emdash-template",
			ArtifactRef: "templates/marketing-cloudflare",
		},
		{
			SiteTemplate: SiteTemplate{
				Code:            "blog",
				Name:            "Blog",
				Description:     "Classic blog with search and RSS",
				EmDashVersion:   "0.1.x",
				TemplateVersion: "1.0.0",
				Features:        []string{"posts", "search", "rss"},
			},
			SourceType:  "emdash-template",
			ArtifactRef: "templates/blog-cloudflare",
		},
		{
			SiteTemplate: SiteTemplate{
				Code:            "portfolio",
				Name:            "Portfolio",
				Description:     "Portfolio for creators and agencies",
				EmDashVersion:   "0.1.x",
				TemplateVersion: "1.0.0",
				Features:        []string{"projects", "gallery", "contact"},
			},
			SourceType:  "emdash-template",
			ArtifactRef: "templates/portfolio-cloudflare",
		},
	}
}

func ApprovedSiteTemplates() []SiteTemplate {
	specs := ApprovedTemplateSpecs()
	items := make([]SiteTemplate, 0, len(specs))
	for _, spec := range specs {
		items = append(items, spec.SiteTemplate)
	}
	return items
}
