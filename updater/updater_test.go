// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package updater

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCompareVersionsAndNormalizeChannel(t *testing.T) {
	if CompareVersions("v1.2.0", "1.1.9") <= 0 {
		t.Fatal("expected 1.2.0 > 1.1.9")
	}
	if CompareVersions("1.2.0", "1.2.0-beta.2") <= 0 {
		t.Fatal("expected stable 1.2.0 > 1.2.0-beta.2")
	}
	if CompareVersions("1.2.0-beta.10", "1.2.0-beta.2") <= 0 {
		t.Fatal("expected numeric pre-release beta.10 > beta.2")
	}
	if NormalizeChannel("beta") != ChannelPrerelease || NormalizeChannel("stable") != ChannelStable {
		t.Fatal("unexpected channel normalization")
	}
}

func TestCheckLatestChannelsRollbackAndHTMLFallback(t *testing.T) {
	releases := []githubReleasePayload{
		{
			TagName:    "v2.1.0-beta.1",
			Name:       "Beta 2.1.0",
			Prerelease: true,
			Body:       "## Highlights\n- **Fast Engine**: 2x faster rendering\n**Full Changelog**: https://github.com/acme/demo/compare/v2.0.0...v2.1.0-beta.1",
			HTMLURL:    "https://github.com/acme/demo/releases/tag/v2.1.0-beta.1",
			Assets: []ReleaseAsset{
				{Name: "demo-linux-amd64.tar.gz", DownloadURL: "https://example.invalid/demo-linux-amd64.tar.gz", Size: 8_000_000},
			},
		},
		{
			TagName:    "v2.0.0",
			Name:       "Stable 2.0.0",
			Prerelease: false,
			Body:       "## What's Changed\n- Fixed layout clipping by @dev in https://github.com/acme/demo/pull/42",
			HTMLURL:    "https://github.com/acme/demo/releases/tag/v2.0.0",
			Assets: []ReleaseAsset{
				{Name: "demo-linux-amd64.tar.gz", DownloadURL: "https://example.invalid/demo-2.0.0.tar.gz", Size: 7_500_000},
				{Name: "demo-linux-amd64.deb", DownloadURL: "https://example.invalid/demo-2.0.0.deb", Size: 7_600_000},
			},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases":
			_ = json.NewEncoder(w).Encode(releases)
		case "/ratelimit":
			w.WriteHeader(http.StatusForbidden)
		case "/html-latest":
			w.Header().Set("Location", "https://github.com/acme/demo/releases/tag/v2.0.0")
			w.WriteHeader(http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	// Stable channel discovers v2.0.0 and surfaces AltPrereleaseVersion v2.1.0-beta.1
	res := CheckLatest(context.Background(), "v1.9.0", Config{
		APIReleasesURL: srv.URL + "/releases",
		Channel:        ChannelStable,
		GOOS:           "linux",
		GOARCH:         "amd64",
		Client:         srv.Client(),
	})
	if res.Status != StatusUpdateAvailable || res.LatestVersion != "2.0.0" || res.AltPrereleaseVersion != "2.1.0-beta.1" {
		t.Fatalf("unexpected stable check result: %+v", res)
	}
	if len(res.Changelog.Items) == 0 {
		t.Fatal("expected parsed changelog items")
	}

	// Prerelease channel picks v2.1.0-beta.1
	preRes := CheckLatest(context.Background(), "v2.0.0", Config{
		APIReleasesURL: srv.URL + "/releases",
		Channel:        ChannelPrerelease,
		GOOS:           "linux",
		GOARCH:         "amd64",
		Client:         srv.Client(),
	})
	if preRes.Status != StatusUpdateAvailable || preRes.LatestVersion != "2.1.0-beta.1" || !preRes.Prerelease {
		t.Fatalf("unexpected prerelease check result: %+v", preRes)
	}

	// Switching from beta back to stable marks IsChannelRollback
	rbRes := CheckLatest(context.Background(), "v2.1.0-beta.1", Config{
		APIReleasesURL: srv.URL + "/releases",
		Channel:        ChannelStable,
		GOOS:           "linux",
		GOARCH:         "amd64",
		Client:         srv.Client(),
	})
	if rbRes.Status != StatusUpdateAvailable || !rbRes.IsChannelRollback || rbRes.LatestVersion != "2.0.0" {
		t.Fatalf("expected channel rollback to 2.0.0, got %+v", rbRes)
	}

	// Rate-limit 403 falls back to HTML redirect
	fbRes := CheckLatest(context.Background(), "v1.0.0", Config{
		APIReleasesURL: srv.URL + "/ratelimit",
		HTMLLatestURL:  srv.URL + "/html-latest",
		Channel:        ChannelStable,
		GOOS:           "linux",
		GOARCH:         "amd64",
		Client:         srv.Client(),
	})
	if fbRes.Status != StatusUpdateAvailable || fbRes.LatestVersion != "2.0.0" {
		t.Fatalf("expected HTML redirect fallback to detect 2.0.0, got %+v", fbRes)
	}
}

func TestRuntimeEnvDetectionAndDownloadVerifyApply(t *testing.T) {
	env := DetectRuntimeEnvironmentWithProbe(EnvProbe{
		GOOS:           "darwin",
		GOARCH:         "arm64",
		ExecutablePath: "/Applications/Demo.app/Contents/MacOS/demo",
	})
	if env.Method != InstallMacApp || env.AppBundlePath != "/Applications/Demo.app" {
		t.Fatalf("expected macOS app bundle detection, got %+v", env)
	}

	// Build a real .tar.gz archive + SHA256SUMS.txt + Ed25519 signature
	tmp := t.TempDir()
	archivePath := filepath.Join(tmp, "demo-linux-amd64.tar.gz")
	f, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	newPayload := []byte("#!/bin/sh\necho upgraded-v2\n")
	_ = tw.WriteHeader(&tar.Header{Name: "demo", Mode: 0o755, Size: int64(len(newPayload))})
	_, _ = tw.Write(newPayload)
	_ = tw.Close()
	_ = gz.Close()
	_ = f.Close()

	archiveBytes, _ := os.ReadFile(archivePath)
	sum := sha256.Sum256(archiveBytes)
	manifest := []byte(hex.EncodeToString(sum[:]) + "  demo-linux-amd64.tar.gz\n")
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	sig := ed25519.Sign(priv, manifest)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pkg":
			_, _ = w.Write(archiveBytes)
		case "/sums":
			_, _ = w.Write(manifest)
		case "/sums.sig":
			_, _ = w.Write([]byte(hex.EncodeToString(sig)))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	targetExe := filepath.Join(tmp, "demo")
	_ = os.WriteFile(targetExe, []byte("old-v1"), 0o755)

	res := Result{
		LatestVersion: "2.0.0",
		ChecksumsURL:  srv.URL + "/sums",
		Env:           RuntimeEnv{GOOS: "linux", GOARCH: "amd64", ExecutablePath: targetExe, Method: InstallPortable},
	}
	cand := CandidateAsset{
		Asset:  ReleaseAsset{Name: "demo-linux-amd64.tar.gz", DownloadURL: srv.URL + "/pkg", Size: int64(len(archiveBytes))},
		Format: FormatPortableTar,
	}

	dl, err := DownloadUpdate(context.Background(), res, cand, srv.Client(), hex.EncodeToString(pub), nil)
	if err != nil {
		t.Fatalf("DownloadUpdate failed: %v", err)
	}
	if !dl.SHA256Verified {
		t.Fatal("expected SHA256Verified == true")
	}

	applied, err := ApplyUpdate(context.Background(), dl, ApplyOptions{BinaryName: "demo"})
	if err != nil {
		t.Fatalf("ApplyUpdate failed: %v", err)
	}
	if applied.RelaunchBin != targetExe {
		t.Fatalf("expected relaunch bin %q, got %q", targetExe, applied.RelaunchBin)
	}
	gotBytes, _ := os.ReadFile(targetExe)
	if string(gotBytes) != string(newPayload) {
		t.Fatalf("expected replaced binary content, got %q", string(gotBytes))
	}
}

func TestUpdaterHeadlessCardAndBannerUI(t *testing.T) {
	ctrl := NewController("v0.5.1", Config{Owner: "scriptk1d", Repo: "nothing"})
	ctrl.ApplyCheckResult(Result{
		Status:         StatusUpdateAvailable,
		Channel:        ChannelStable,
		CurrentVersion: "0.5.1",
		LatestVersion:  "0.6.0",
		AssetName:      "nothing-showcase-linux-amd64.tar.gz",
		AssetSize:      12_400_000,
		Env:            RuntimeEnv{GOOS: "linux", GOARCH: "amd64", Method: InstallPortable},
		Changelog:      ParseConciseChangelog("## Highlights\n- **Updater**: Added pure-Go online updater\n- **Workbench**: Added modular kernel", "0.6.0", "nothing"),
	})

	tester := ui.NewTester(func() {
		ui.Column().Children(func() {
			RenderBanner(ctrl, func() {})
			RenderCard(ctrl, CardOptions{})
		})
	}, 720, 420)
	defer tester.Close()

	if !tester.HasText("Update available: v0.5.1 -> v0.6.0") {
		t.Fatal("expected update available status text in RenderCard")
	}
	if !tester.HasText("Download Update") {
		t.Fatal("expected Download Update button")
	}
	if !tester.HasText("New version v0.6.0 is available") {
		t.Fatal("expected RenderBanner notification")
	}
}

func TestClassifyAndRankStrictArchitectures(t *testing.T) {
	cases := []struct {
		name     string
		wantOS   string
		wantArch string
		wantUni  bool
	}{
		{"myl4uncher-v0.4.4-linux-loong64.tar.gz", "linux", "loong64", false},
		{"app-v1.0.0-linux-loongarch64.tar.gz", "linux", "loong64", false},
		{"app-v1.0.0-linux-riscv64.tar.gz", "linux", "riscv64", false},
		{"app-v1.0.0-linux-386.tar.gz", "linux", "386", false},
		{"app-v1.0.0-windows-386-setup.exe", "windows", "386", false},
		{"app-v1.0.0-windows-i686-portable.zip", "windows", "386", false},
		{"app-v1.0.0-macos-universal.dmg", "darwin", "universal", true},
		{"app-v1.386.0-linux-amd64.tar.gz", "linux", "amd64", false},
	}
	for _, tc := range cases {
		goos, _, arch, uni := ClassifyAssetFormat(tc.name)
		if goos != tc.wantOS || arch != tc.wantArch || uni != tc.wantUni {
			t.Fatalf("ClassifyAssetFormat(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tc.name, goos, arch, uni, tc.wantOS, tc.wantArch, tc.wantUni)
		}
	}

	assets := []ReleaseAsset{
		{Name: "app-v1.0.0-linux-amd64.tar.gz"},
		{Name: "app-v1.0.0-linux-loong64.tar.gz"},
		{Name: "app-v1.0.0-linux-riscv64.tar.gz"},
		{Name: "app-v1.0.0-linux-386.tar.gz"},
		{Name: "app-v1.0.0-linux-universal.tar.gz"},
	}

	for _, goarch := range []string{"amd64", "loong64", "riscv64", "386"} {
		cands, _ := RankCandidateAssets(assets, RuntimeEnv{GOOS: "linux", GOARCH: goarch, Method: InstallPortable})
		if len(cands) != 2 {
			t.Fatalf("for linux/%s expected 2 candidates (exact + universal), got %d: %+v", goarch, len(cands), cands)
		}
		wantTop := "app-v1.0.0-linux-" + goarch + ".tar.gz"
		if cands[0].Asset.Name != wantTop || !cands[0].Recommended {
			t.Fatalf("for linux/%s expected top candidate %q, got %+v", goarch, wantTop, cands[0])
		}
		if cands[1].Asset.Name != "app-v1.0.0-linux-universal.tar.gz" || !cands[1].IsUniversal {
			t.Fatalf("for linux/%s expected universal fallback second, got %+v", goarch, cands[1])
		}
	}
}
