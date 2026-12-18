package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara2060"`) ||
		!strings.Contains(rec.Body.String(), `"porta":20600`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ranking"`) {
		t.Fatalf("demo %d", rec.Code)
	}
}

func TestPostLabAndBadInput(t *testing.T) {
	h := handler()
	body := `{"systems":[{"name":"A","area_m2":10,"layers":2,"yield_kg_m2_year":10,"water_l_per_kg":5,"energy_kwh_per_kg":1,"protein_g_per_kg":50}]}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/lab", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"annual_kg":200`) {
		t.Fatalf("lab %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/lab", strings.NewReader(`{bad`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad input code=%d", rec.Code)
	}
}

func dictKeys(lang string) []string {
	start := strings.Index(pageHTML, `"`+lang+`": {`)
	if start < 0 {
		return nil
	}
	rest := pageHTML[start:]
	end := strings.Index(rest, `}, "`)
	if lang == "es" {
		end = strings.Index(rest, "}};")
	}
	if end < 0 {
		end = len(rest)
	}
	seg := rest[:end]
	re := regexp.MustCompile(`"([a-z_]+)":`)
	seen := map[string]bool{}
	var keys []string
	for _, m := range re.FindAllStringSubmatch(seg, -1) {
		if m[1] != lang && !seen[m[1]] {
			seen[m[1]] = true
			keys = append(keys, m[1])
		}
	}
	sort.Strings(keys)
	return keys
}

func TestTrilingualKeysEquivalent(t *testing.T) {
	en, pt, es := dictKeys("en"), dictKeys("pt"), dictKeys("es")
	if len(en) < 22 {
		t.Fatalf("only %d en keys: %v", len(en), en)
	}
	if strings.Join(en, ",") != strings.Join(pt, ",") ||
		strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("keys differ en=%v pt=%v es=%v", en, pt, es)
	}
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara2060-lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s", f)
		}
		for _, needle := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), needle) {
				t.Fatalf("%s missing %s", f, needle)
			}
		}
	}
}
