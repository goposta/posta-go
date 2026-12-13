package posta

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTemplatesImportHTMLUploadsFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/workspaces/current/templates/import-html" {
			t.Errorf("path = %s", r.URL.Path)
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		body, _ := io.ReadAll(file)
		if header.Filename != "welcome.html" || string(body) != "<h1>Hi</h1>" {
			t.Errorf("got %q = %q", header.Filename, body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":7,"name":"welcome"}}`))
	}))
	defer srv.Close()

	tpl, err := New(srv.URL, "psk_test").Templates.ImportHTML("welcome.html", []byte("<h1>Hi</h1>"))
	if err != nil {
		t.Fatal(err)
	}
	if tpl.ID != 7 || tpl.Name != "welcome" {
		t.Errorf("template = %+v", tpl)
	}
}

func TestTemplatesImportMatchesServerShape(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":1,"name":"welcome"}}`))
	}))
	defer srv.Close()

	_, err := New(srv.URL, "psk_test").Templates.Import(&TemplateExport{
		Name:        "welcome",
		DisplayName: "Welcome",
		Versions: []TemplateExportVersion{{
			Version:    1,
			IsActive:   true,
			Stylesheet: &TemplateExportStylesheet{Name: "brand", DisplayName: "Brand", CSS: "p{}"},
			Localizations: []TemplateExportLocalization{{
				Language: "en", SubjectTemplate: "Hi", HTMLTemplate: "<p>Hi</p>",
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["name"] != "welcome" || got["display_name"] != "Welcome" {
		t.Errorf("name = %v, display_name = %v", got["name"], got["display_name"])
	}
	v := got["versions"].([]any)[0].(map[string]any)
	if v["is_active"] != true {
		t.Errorf("is_active not sent: %v", v)
	}
	if ss, _ := v["stylesheet"].(map[string]any); ss["name"] != "brand" || ss["display_name"] != "Brand" || ss["css"] != "p{}" {
		t.Errorf("stylesheet = %v", v["stylesheet"])
	}
	loc := v["localizations"].([]any)[0].(map[string]any)
	if _, ok := loc["id"]; ok {
		t.Errorf("localization carries server-side fields: %v", loc)
	}
}

func TestTemplatesActivateVersionIfSendsExpectedHash(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/workspaces/current/templates/3/activate/9" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("expected_active_hash"); got != "v1:abc" {
			t.Errorf("expected_active_hash = %q", got)
		}
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"success":false,"error":{"message":"the active version changed"}}`))
	}))
	defer srv.Close()

	_, err := New(srv.URL, "psk_test").Templates.ActivateVersionIf(3, 9, "v1:abc")
	if !IsConflict(err) {
		t.Fatalf("err = %v, want a conflict", err)
	}
}
