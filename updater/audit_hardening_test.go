// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubReleaseProvider struct {
	releases []Release
}

func (s stubReleaseProvider) FetchReleases(ctx context.Context, ch Channel) ([]Release, error) {
	return s.releases, nil
}

func TestUpdaterCustomReleaseProvider(t *testing.T) {
	cfg := Config{
		AppName: "demo",
		GOOS:    "linux",
		GOARCH:  "amd64",
		Provider: stubReleaseProvider{
			releases: []Release{{
				TagName: "v1.2.0",
				Name:    "Release 1.2.0",
				Assets: []ReleaseAsset{
					{Name: "demo-linux-amd64.tar.gz", DownloadURL: "https://example.invalid/demo-linux-amd64.tar.gz"},
					{Name: "SHA256SUMS.txt", DownloadURL: "https://example.invalid/SHA256SUMS.txt"},
				},
			}},
		},
	}
	res := CheckLatest(context.Background(), "v1.0.0", cfg)
	if res.Status != StatusUpdateAvailable || res.LatestVersion != "1.2.0" {
		t.Fatalf("expected update to v1.2.0, got %+v", res)
	}
}

func TestUpdaterFailClosedEd25519RequiresChecksums(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("payload-bytes"))
	}))
	defer srv.Close()

	res := Result{
		Status:      StatusUpdateAvailable,
		AssetName:   "demo-linux-amd64.tar.gz",
		DownloadURL: srv.URL + "/demo-linux-amd64.tar.gz",
	}
	_, err := DownloadUpdate(context.Background(), res, CandidateAsset{}, srv.Client(), strings.Repeat("aa", 32), nil)
	if err == nil {
		t.Fatal("expected fail-closed error when Ed25519 pubkey is configured without ChecksumsURL")
	}
}
