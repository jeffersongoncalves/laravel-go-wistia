package wistia_test

import (
	"errors"
	"net/url"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-wistia"
)

func client() *wistia.Client {
	cfg := wistia.DefaultConfig()
	cfg.Token = "tok"
	return wistia.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{wistia.New()}})
	http := httpclienttest.New(app).
		Respond("*/medias.json*", httpclienttest.JSON([]any{map[string]any{"hashed_id": "m1"}, map[string]any{"hashed_id": "m2"}})).
		Respond("*", httpclienttest.JSON(map[string]any{"id": 1}))
	ctx := app.Context()
	w := client()

	medias, err := w.Medias(ctx, url.Values{"project_id": {"p1"}, "per_page": {"10"}})
	if err != nil || len(medias) != 2 || medias[1]["hashed_id"] != "m2" {
		t.Fatalf("medias = %v, %v", medias, err)
	}
	public := false
	if _, err := w.CreateProject(ctx, "Demos", &public, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := w.MediaStatsByDate(ctx, "m1", "2026-12-01", ""); err != nil {
		t.Fatal(err)
	}
	if err := w.DeleteMedia(ctx, "m1"); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.wistia.com/v1/medias.json?per_page=10&project_id=p1" || !sent[0].HasHeader("Authorization", "Basic dG9rOg==") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	if body, _ := sent[1].JSON[map[string]any](); !reflect.DeepEqual(body, map[string]any{"name": "Demos", "public": false}) {
		t.Errorf("sent[1] = %v", body)
	}
	if sent[2].URL != "https://api.wistia.com/v1/stats/medias/m1/by_date.json?start_date=2026-12-01" {
		t.Errorf("sent[2] = %s", sent[2].URL)
	}
	if sent[3].Method != "DELETE" {
		t.Errorf("sent[3] = %s", sent[3].Method)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"error": "Media not found"}).WithStatus(404))

	_, err := client().Media(app.Context(), "nope")
	var api *wistia.APIError
	if !errors.As(err, &api) || api.Status != 404 || api.Message != "Media not found" {
		t.Errorf("err = %v", err)
	}
}
