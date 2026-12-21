package api

import (
	"regexp"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
)

const (
	problemRef = "#/components/responses/Problem"
	// tooManyRef is a problem with a Retry-After header, for a 429.
	tooManyRef = "#/components/responses/TooManyRequests"
)

var camelCase = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)

// TestSpecFollowsTheConventions holds api/openapi.yaml to the rules docs/development.md lists, so the
// generated Go and TypeScript stay predictable.
func TestSpecFollowsTheConventions(t *testing.T) {
	spec, err := apigen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	if err := spec.Validate(t.Context()); err != nil {
		t.Fatalf("the spec is invalid: %v", err)
	}
	if !spec.IsOpenAPI31OrLater() {
		t.Errorf("the spec is OpenAPI %s, want 3.1", spec.OpenAPI)
	}

	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			at := method + " " + path
			if op.OperationID == "" || len(op.Tags) == 0 {
				t.Errorf("%s: needs an operationId and a tag", at)
			}
			if def := op.Responses.Default(); def == nil || def.Ref != problemRef {
				t.Errorf("%s: the default response must be %s", at, problemRef)
			}
			for code, resp := range op.Responses.Map() {
				if (strings.HasPrefix(code, "4") || strings.HasPrefix(code, "5")) && resp.Ref != problemRef &&
					(code != "429" || resp.Ref != tooManyRef) {
					t.Errorf("%s: response %s must be %s (a 429 may be %s)", at, code, problemRef, tooManyRef)
				}
				if resp.Value == nil {
					continue
				}
				for mediaType, content := range resp.Value.Content {
					checkSchema(t, at+" "+code+" "+mediaType, content.Schema)
				}
			}
		}
	}
	for name, schema := range spec.Components.Schemas {
		checkSchema(t, "#/components/schemas/"+name, schema)
	}
}

// checkSchema checks a schema written in place; a reference is checked where it is defined.
func checkSchema(t *testing.T, at string, ref *openapi3.SchemaRef) {
	t.Helper()
	if ref == nil || ref.Ref != "" || ref.Value == nil {
		return
	}
	s := ref.Value
	if s.Nullable {
		t.Errorf("%s: nullable is OpenAPI 3.0; write type: [T, \"null\"]", at)
	}
	if len(s.OneOf) > 0 && allConst(s.OneOf) {
		t.Errorf("%s: a oneOf of consts generates a struct; write type: string with enum", at)
	}
	for name, prop := range s.Properties {
		if !camelCase.MatchString(name) {
			t.Errorf("%s: property %q is not camelCase", at, name)
		}
		checkSchema(t, at+"/"+name, prop)
	}
	checkSchema(t, at+"/items", s.Items)
	checkSchema(t, at+"/additionalProperties", s.AdditionalProperties.Schema)
	for _, group := range []openapi3.SchemaRefs{s.AllOf, s.OneOf, s.AnyOf} {
		for _, sub := range group {
			checkSchema(t, at, sub)
		}
	}
}

func allConst(refs openapi3.SchemaRefs) bool {
	for _, r := range refs {
		if r.Value == nil || r.Value.Const == nil {
			return false
		}
	}
	return true
}
