package httpapi

import (
	"testing"
)

func TestRouteAction(t *testing.T) {
	cases := map[string]string{
		"PUT /inventory":                        "inventory.update",
		"DELETE /knowledge/eval-cases/:id":      "knowledge.eval-cases.delete",
		"POST /knowledge/documents/:id/publish": "knowledge.documents.publish.create",
	}
	for route, want := range cases {
		if got := routeAction(route); got != want {
			t.Errorf("routeAction(%q) = %q，期望 %q", route, got, want)
		}
	}
}
