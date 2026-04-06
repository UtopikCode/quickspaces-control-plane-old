package docs

import (
	"strings"
	"testing"
)

func TestDocTemplateContainsSwaggerVersion(t *testing.T) {
	if len(docTemplate) == 0 {
		t.Fatal("expected docTemplate to contain content")
	}
	if !strings.Contains(docTemplate, `"swagger": "2.0"`) {
		t.Fatalf("expected swagger version 2.0 in docTemplate")
	}
}
