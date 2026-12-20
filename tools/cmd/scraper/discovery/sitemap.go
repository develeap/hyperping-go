// Copyright (c) 2026 Develeap
// SPDX-License-Identifier: MPL-2.0

// Package discovery locates Hyperping API documentation URLs via sitemap.xml.
// This replaces the headless-browser approach: the sitemap already enumerates
// every /docs/api/* path, so no browser-based navigation is required.
package discovery

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	defaultSitemapURL = "https://hyperping.com/sitemap.xml"
	apiPathPrefix     = "/docs/api/"
	httpTimeout       = 15 * time.Second
)

// DiscoveredURL is a single API documentation page found in the sitemap.
type DiscoveredURL struct {
	URL     string // Full URL, e.g. "https://hyperping.com/docs/api/monitors/create"
	DocPath string // Relative path used as mapping key, e.g. "monitors/create"
	Section string // Top-level resource section, e.g. "monitors"
}

// sitemapXML is used to decode a sitemap.xml <urlset> or <sitemapindex>.
type sitemapXML struct {
	XMLName  xml.Name
	URLs     []sitemapLoc `xml:"url"`
	Sitemaps []sitemapLoc `xml:"sitemap"`
}

type sitemapLoc struct {
	Loc string `xml:"loc"`
}

// maxSitemapDepth bounds how many levels of sitemap index are followed.
const maxSitemapDepth = 3

// DiscoverFromSitemap fetches the Hyperping sitemap and returns all /docs/api/* entries.
// A sitemap index is followed to its child sitemaps.
// Pass an empty string to use the default sitemap URL.
func DiscoverFromSitemap(sitemapURL string) ([]DiscoveredURL, error) {
	if sitemapURL == "" {
		sitemapURL = defaultSitemapURL
	}

	client := &http.Client{Timeout: httpTimeout}
	locs, err := collectLocs(client, sitemapURL, 0)
	if err != nil {
		return nil, err
	}

	return filterAPIURLs(sitemapXML{URLs: locs}), nil
}

// collectLocs returns every <url><loc> under sitemapURL, recursing into
// <sitemapindex> entries.
func collectLocs(client *http.Client, sitemapURL string, depth int) ([]sitemapLoc, error) {
	resp, err := client.Get(sitemapURL)
	if err != nil {
		return nil, fmt.Errorf("discovery: fetch sitemap: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("discovery: sitemap %s returned HTTP %d", sitemapURL, resp.StatusCode)
	}

	var sm sitemapXML
	if err := xml.NewDecoder(resp.Body).Decode(&sm); err != nil {
		return nil, fmt.Errorf("discovery: parse sitemap XML: %w", err)
	}

	locs := sm.URLs
	if len(sm.Sitemaps) > 0 && depth < maxSitemapDepth {
		for _, child := range sm.Sitemaps {
			childLocs, err := collectLocs(client, child.Loc, depth+1)
			if err != nil {
				return nil, err
			}
			locs = append(locs, childLocs...)
		}
	}

	return locs, nil
}

// filterAPIURLs extracts /docs/api/* entries and converts them to DiscoveredURL.
func filterAPIURLs(sm sitemapXML) []DiscoveredURL {
	var results []DiscoveredURL
	seen := make(map[string]bool)

	for _, u := range sm.URLs {
		loc := u.Loc
		idx := strings.Index(loc, apiPathPrefix)
		if idx == -1 {
			continue
		}

		docPath := loc[idx+len(apiPathPrefix):]
		docPath = strings.TrimSuffix(docPath, "/")
		if docPath == "" || seen[docPath] {
			continue
		}

		seen[docPath] = true
		section := strings.SplitN(docPath, "/", 2)[0]

		results = append(results, DiscoveredURL{
			URL:     loc,
			DocPath: docPath,
			Section: section,
		})
	}

	return results
}
