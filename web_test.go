package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealthAndDemoEndpoints(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1004" || health["porta"] != float64(10040) {
		t.Fatalf("health = %v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("demo status %v err %v", resp.StatusCode, err)
	}
	resp.Body.Close()
}

func TestSimulateEndpoint(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	body, _ := json.Marshal(DemoInput())
	resp, err := http.Post(srv.URL+"/api/simulate", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var res Result
	json.NewDecoder(resp.Body).Decode(&res)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || res.PeakDischarge <= res.DischargeM3S {
		t.Fatalf("status %d result %+v", resp.StatusCode, res)
	}
	resp, _ = http.Post(srv.URL+"/api/simulate", "application/json", strings.NewReader(`{"width_m":-1}`))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid input: status %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func dictKeys(t *testing.T, lang string) []string {
	t.Helper()
	re := regexp.MustCompile(`(?s)\n` + lang + `: \{([^}]*)\}`)
	m := re.FindStringSubmatch(paginaHTML)
	if m == nil {
		t.Fatalf("dictionary %s not found in page", lang)
	}
	keyRe := regexp.MustCompile(`"([A-Za-z]+)":`)
	var keys []string
	for _, km := range keyRe.FindAllStringSubmatch(m[1], -1) {
		keys = append(keys, km[1])
	}
	sort.Strings(keys)
	return keys
}

func TestPageTrilingualEquivalentKeys(t *testing.T) {
	en, pt, es := dictKeys(t, "en"), dictKeys(t, "pt"), dictKeys(t, "es")
	if len(en) < 30 {
		t.Fatalf("too few i18n keys: %d", len(en))
	}
	if strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("key sets differ:\nen=%v\npt=%v\nes=%v", en, pt, es)
	}
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1004-lang", `|| "en"`, `lang="en"`, "minmax(min(100%"} {
		if !strings.Contains(paginaHTML, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	if strings.Contains(paginaHTML, "http://") || strings.Contains(paginaHTML, "https://") {
		t.Fatal("page must not reference external resources (no CDN)")
	}
}

func TestReadmesExistAndLinkEachOther(t *testing.T) {
	files := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif", "River Lab"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif", "Laboratório de Rios"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif", "Laboratorio de Ríos"},
	}
	for name, wants := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, want := range wants {
			if !strings.Contains(string(data), want) {
				t.Fatalf("%s missing %q", name, want)
			}
		}
	}
}
