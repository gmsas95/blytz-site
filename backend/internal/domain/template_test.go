package domain

import "testing"

func TestApprovedTemplateSpecs(t *testing.T) {
	specs := ApprovedTemplateSpecs()
	if len(specs) != 3 {
		t.Fatalf("expected 3 approved templates, got %d", len(specs))
	}

	for _, spec := range specs {
		if spec.Code == "" || spec.SourceType == "" || spec.ArtifactRef == "" {
			t.Fatalf("template spec must be fully populated: %+v", spec)
		}
	}
}
