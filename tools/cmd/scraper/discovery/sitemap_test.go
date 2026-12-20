// Copyright (c) 2026 Develeap
// SPDX-License-Identifier: MPL-2.0

package discovery

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiscoverFromSitemap_Index(t *testing.T) {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()

	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `<sitemapindex><sitemap><loc>%s/sitemap-0.xml</loc></sitemap></sitemapindex>`, srv.URL)
	})
	mux.HandleFunc("/sitemap-0.xml", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<urlset>
<url><loc>https://hyperping.com/docs/api/monitors/create</loc></url>
<url><loc>https://hyperping.com/pricing</loc></url></urlset>`)
	})

	got, err := DiscoverFromSitemap(srv.URL + "/sitemap.xml")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].DocPath != "monitors/create" || got[0].Section != "monitors" {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestDiscoverFromSitemap_Flat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<urlset><url><loc>https://hyperping.com/docs/api/incidents/list</loc></url></urlset>`)
	}))
	defer srv.Close()

	got, err := DiscoverFromSitemap(srv.URL)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v, err %v", got, err)
	}
}
