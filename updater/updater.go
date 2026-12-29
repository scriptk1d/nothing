// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package updater provides a 100% pure-Go (CGO_ENABLED=0), zero-sibling-dependency
// online GitHub Release update checker, streaming SHA-256/Ed25519 package downloader,
// cross-platform atomic installer/relauncher, concise changelog parser, and reactive
// GPU update center UI for MyGo desktop applications.
package updater

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// DefaultTimeout is the default network timeout for GitHub Release update checks.
const DefaultTimeout = 8 * time.Second

// Channel identifies whether update checks target formal Stable releases or include Pre-release (Beta) builds.
type Channel string

const (
	ChannelStable     Channel = "stable"
	ChannelPrerelease Channel = "prerelease"
)

// NormalizeChannel normalizes user or config channel strings to ChannelStable or ChannelPrerelease.
func NormalizeChannel(raw string) Channel {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "prerelease", "pre-release", "beta", "test", "testing", "preview", "rc", "nightly":
		return ChannelPrerelease
	default:
		return ChannelStable
	}
}

// IsPrereleaseVersion reports whether v carries a SemVer pre-release suffix (e.g. "2.3.4-beta.1").
func IsPrereleaseVersion(v string) bool {
	return parseSemver(v).pre != ""
}

// Status classifies the outcome of an online update check.
type Status string

const (
	StatusIdle            Status = "idle"
	StatusChecking        Status = "checking"
	StatusUpToDate        Status = "up_to_date"
	StatusUpdateAvailable Status = "update_available"
	StatusNoReleaseYet    Status = "no_release_yet"
	StatusError           Status = "error"
)

// ReleaseAsset describes a downloadable release artifact attached to a GitHub release.
type ReleaseAsset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"browser_download_url"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
}

// Result holds the structured, UI-ready result of checking for the latest release.
type Result struct {
	Status               Status
	Channel              Channel
	CurrentVersion       string
	LatestVersion        string
	Prerelease           bool
	IsChannelRollback    bool
	AltPrereleaseVersion string
	AltPrereleaseHTMLURL string
	ReleaseTitle         string
	ReleaseNotes         string
	Changelog            ParsedChangelog
	PublishedAt          string
	HTMLURL              string
	DownloadURL          string
	AssetName            string
	AssetSize            int64
	MatchedFormat        PackageFormat
	Candidates           []CandidateAsset
	NeedsAssetChoice     bool
	ChecksumsURL         string
	SignatureURL         string
	Env                  RuntimeEnv
	CheckedAt            string
	ErrorMessage         string
}

// Release represents a provider-agnostic software release record.
type Release struct {
	TagName     string
	Name        string
	Body        string
	Draft       bool
	Prerelease  bool
	PublishedAt string
	HTMLURL     string
	Assets      []ReleaseAsset
}

// ReleaseProvider abstracts release discovery (GitHub Releases, GitLab, Gitea, S3/CDN, or custom APIs).
type ReleaseProvider interface {
	FetchReleases(ctx context.Context, channel Channel) ([]Release, error)
}

// ChecksumVerifier abstracts integrity and cryptographic signature verification for downloaded updates.
type ChecksumVerifier interface {
	Verify(ctx context.Context, localPath, assetName, sha256Hex string, res Result) (verified bool, err error)
}

// Config configures the target repository, endpoints, binary identity, and update channel.
type Config struct {
	// Owner and Repo identify the GitHub repository (e.g. "owner", "app").
	// Used to build default GitHub API and HTML URLs when explicit URL overrides are empty.
	Owner string
	Repo  string
	// AppName is the human-readable application name (defaults to Repo).
	AppName string
	// BinaryName is the executable base name inside archives (defaults to AppName/Repo).
	BinaryName string
	// FlatpakID is the optional Flatpak application ID (e.g. "io.github.owner.app").
	FlatpakID string

	APILatestURL   string
	APIReleasesURL string
	HTMLLatestURL  string
	ReleasesURL    string
	Channel        Channel
	GOOS           string
	GOARCH         string
	EnvOverride    *RuntimeEnv
	Client         *http.Client
	// Ed25519PubKeyHex optionally enforces detached Ed25519 signature verification over SHA256SUMS.txt.
	Ed25519PubKeyHex string
	// Provider optionally replaces the default GitHub Releases HTTP fetcher.
	Provider ReleaseProvider
	// Verifier optionally replaces the default SHA-256 / Ed25519 verification logic.
	Verifier ChecksumVerifier
	// MaxDownloadBytes caps streamed update downloads (defaults to 512 MiB when <= 0).
	MaxDownloadBytes int64
}

func (c Config) resolvedAppName() string {
	if s := strings.TrimSpace(c.AppName); s != "" {
		return s
	}
	if s := strings.TrimSpace(c.Repo); s != "" {
		return s
	}
	return "app"
}

func (c Config) resolvedBinaryName() string {
	if s := strings.TrimSpace(c.BinaryName); s != "" {
		return s
	}
	return strings.ToLower(c.resolvedAppName())
}

func (c Config) resolvedEndpoints() (apiURL, htmlLatestURL, releasesURL string) {
	owner := strings.TrimSpace(c.Owner)
	repo := strings.TrimSpace(c.Repo)
	baseRepo := ""
	if owner != "" && repo != "" {
		baseRepo = fmt.Sprintf("https://github.com/%s/%s", owner, repo)
	}
	releasesURL = strings.TrimSpace(c.ReleasesURL)
	if releasesURL == "" && baseRepo != "" {
		releasesURL = baseRepo + "/releases"
	}
	htmlLatestURL = strings.TrimSpace(c.HTMLLatestURL)
	if htmlLatestURL == "" && baseRepo != "" {
		htmlLatestURL = baseRepo + "/releases/latest"
	}
	apiURL = strings.TrimSpace(c.APIReleasesURL)
	if apiURL == "" {
		if strings.TrimSpace(c.APILatestURL) != "" {
			apiURL = strings.TrimSpace(c.APILatestURL)
		} else if owner != "" && repo != "" {
			apiURL = fmt.Sprintf("https://api.github.com/repos/%s/%s/releases?per_page=15", owner, repo)
		}
	}
	return apiURL, htmlLatestURL, releasesURL
}

type githubReleasePayload struct {
	TagName     string         `json:"tag_name"`
	Name        string         `json:"name"`
	Body        string         `json:"body"`
	HTMLURL     string         `json:"html_url"`
	PublishedAt string         `json:"published_at"`
	Draft       bool           `json:"draft"`
	Prerelease  bool           `json:"prerelease"`
	Assets      []ReleaseAsset `json:"assets"`
}

var htmlReleaseTagRe = regexp.MustCompile(`/releases/tag/(v?[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z._-]+)?)`)

// CheckLatest queries the configured GitHub Release endpoints on the requested update channel
// and compares against currentVersion. Invoke from a background goroutine so UI never blocks.
func CheckLatest(ctx context.Context, currentVersion string, cfg Config) Result {
	ch := NormalizeChannel(string(cfg.Channel))
	apiURL, htmlURL, releasesURL := cfg.resolvedEndpoints()
	curNorm := NormalizeVersion(currentVersion)
	nowText := time.Now().Format("15:04:05")

	if cfg.Provider == nil && apiURL == "" {
		return Result{
			Status:         StatusError,
			Channel:        ch,
			CurrentVersion: curNorm,
			HTMLURL:        releasesURL,
			CheckedAt:      nowText,
			ErrorMessage:   "updater: repository Owner/Repo or APIReleasesURL is required",
		}
	}

	goos := strings.TrimSpace(cfg.GOOS)
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := strings.TrimSpace(cfg.GOARCH)
	if goarch == "" {
		goarch = runtime.GOARCH
	}

	var env RuntimeEnv
	if cfg.EnvOverride != nil {
		env = *cfg.EnvOverride
		if strings.TrimSpace(env.GOOS) == "" {
			env.GOOS = goos
		}
		if strings.TrimSpace(env.GOARCH) == "" {
			env.GOARCH = goarch
		}
	} else if strings.TrimSpace(cfg.GOOS) != "" || strings.TrimSpace(cfg.GOARCH) != "" {
		env = RuntimeEnv{
			GOOS:   goos,
			GOARCH: goarch,
		}
	} else {
		env = DetectRuntimeEnvironment(cfg.resolvedAppName(), cfg.resolvedBinaryName(), cfg.FlatpakID)
	}

	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
		defer cancel()
	}

	if cfg.Provider != nil {
		customReleases, provErr := cfg.Provider.FetchReleases(ctx, ch)
		if provErr != nil {
			return Result{
				Status:         StatusError,
				Channel:        ch,
				CurrentVersion: curNorm,
				HTMLURL:        releasesURL,
				Env:            env,
				CheckedAt:      nowText,
				ErrorMessage:   provErr.Error(),
			}
		}
		releases := make([]githubReleasePayload, 0, len(customReleases))
		for _, r := range customReleases {
			releases = append(releases, githubReleasePayload{
				TagName:     r.TagName,
				Name:        r.Name,
				Body:        r.Body,
				Draft:       r.Draft,
				Prerelease:  r.Prerelease,
				PublishedAt: r.PublishedAt,
				HTMLURL:     r.HTMLURL,
				Assets:      r.Assets,
			})
		}
		return selectReleaseForChannel(releases, curNorm, ch, env, releasesURL, nowText, cfg.resolvedAppName())
	}

	httpClient := cfg.Client
	if httpClient == nil {
		httpClient = &http.Client{Timeout: DefaultTimeout}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return Result{
			Status:         StatusError,
			Channel:        ch,
			CurrentVersion: curNorm,
			HTMLURL:        releasesURL,
			CheckedAt:      nowText,
			ErrorMessage:   err.Error(),
		}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", cfg.resolvedBinaryName()+"-updater/"+curNorm)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := httpClient.Do(req)
	if err != nil {
		return Result{
			Status:         StatusError,
			Channel:        ch,
			CurrentVersion: curNorm,
			HTMLURL:        releasesURL,
			CheckedAt:      nowText,
			ErrorMessage:   err.Error(),
		}
	}
	bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	_ = resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		if readErr != nil {
			return Result{
				Status:         StatusError,
				Channel:        ch,
				CurrentVersion: curNorm,
				HTMLURL:        releasesURL,
				CheckedAt:      nowText,
				ErrorMessage:   readErr.Error(),
			}
		}
		trimmed := bytes.TrimSpace(bodyBytes)
		var releases []githubReleasePayload
		if len(trimmed) > 0 && trimmed[0] == '[' {
			if decErr := json.Unmarshal(trimmed, &releases); decErr != nil {
				return Result{
					Status:         StatusError,
					Channel:        ch,
					CurrentVersion: curNorm,
					HTMLURL:        releasesURL,
					CheckedAt:      nowText,
					ErrorMessage:   fmt.Sprintf("decode release list: %v", decErr),
				}
			}
		} else {
			var single githubReleasePayload
			if decErr := json.Unmarshal(trimmed, &single); decErr != nil {
				return Result{
					Status:         StatusError,
					Channel:        ch,
					CurrentVersion: curNorm,
					HTMLURL:        releasesURL,
					CheckedAt:      nowText,
					ErrorMessage:   fmt.Sprintf("decode release: %v", decErr),
				}
			}
			if strings.TrimSpace(single.TagName) != "" {
				releases = []githubReleasePayload{single}
			}
		}
		return selectReleaseForChannel(releases, curNorm, ch, env, releasesURL, nowText, cfg.resolvedAppName())

	case http.StatusNotFound:
		return Result{
			Status:         StatusNoReleaseYet,
			Channel:        ch,
			CurrentVersion: curNorm,
			HTMLURL:        releasesURL,
			Env:            env,
			CheckedAt:      nowText,
		}

	case http.StatusForbidden, http.StatusTooManyRequests:
		if htmlURL != "" {
			if fb, ok := fallbackCheckViaHTMLRedirect(ctx, httpClient, htmlURL, curNorm, ch, env, releasesURL, nowText); ok {
				return fb
			}
		}
		return Result{
			Status:         StatusError,
			Channel:        ch,
			CurrentVersion: curNorm,
			HTMLURL:        releasesURL,
			Env:            env,
			CheckedAt:      nowText,
			ErrorMessage:   fmt.Sprintf("GitHub API rate limited (HTTP %d)", resp.StatusCode),
		}

	default:
		return Result{
			Status:         StatusError,
			Channel:        ch,
			CurrentVersion: curNorm,
			HTMLURL:        releasesURL,
			Env:            env,
			CheckedAt:      nowText,
			ErrorMessage:   fmt.Sprintf("unexpected HTTP status %d", resp.StatusCode),
		}
	}
}

func selectReleaseForChannel(
	releases []githubReleasePayload,
	curNorm string,
	ch Channel,
	env RuntimeEnv,
	releasesURL string,
	nowText string,
	appName string,
) Result {
	var bestStable *githubReleasePayload
	var bestPre *githubReleasePayload

	for i := range releases {
		r := &releases[i]
		if r.Draft || strings.TrimSpace(r.TagName) == "" {
			continue
		}
		isPre := r.Prerelease || IsPrereleaseVersion(r.TagName)
		if isPre {
			if bestPre == nil || CompareVersions(r.TagName, bestPre.TagName) > 0 {
				bestPre = r
			}
		} else {
			if bestStable == nil || CompareVersions(r.TagName, bestStable.TagName) > 0 {
				bestStable = r
			}
		}
	}

	var chosen *githubReleasePayload
	var altPre *githubReleasePayload

	if ch == ChannelPrerelease {
		if bestPre != nil && bestStable != nil {
			if CompareVersions(bestPre.TagName, bestStable.TagName) >= 0 {
				chosen = bestPre
			} else {
				chosen = bestStable
			}
		} else if bestPre != nil {
			chosen = bestPre
		} else {
			chosen = bestStable
		}
	} else {
		chosen = bestStable
		if bestPre != nil && (bestStable == nil || CompareVersions(bestPre.TagName, bestStable.TagName) > 0) {
			altPre = bestPre
		}
	}

	if chosen == nil {
		res := Result{
			Status:         StatusNoReleaseYet,
			Channel:        ch,
			CurrentVersion: curNorm,
			HTMLURL:        releasesURL,
			Env:            env,
			CheckedAt:      nowText,
		}
		if altPre != nil {
			res.AltPrereleaseVersion = NormalizeVersion(altPre.TagName)
			res.AltPrereleaseHTMLURL = altPre.HTMLURL
		}
		return res
	}

	latestNorm := NormalizeVersion(chosen.TagName)
	chosenIsPre := chosen.Prerelease || IsPrereleaseVersion(chosen.TagName)
	curIsPre := IsPrereleaseVersion(curNorm)

	cmp := CompareVersions(latestNorm, curNorm)
	status := StatusUpToDate
	isRollback := false

	if cmp > 0 {
		status = StatusUpdateAvailable
	} else if ch == ChannelStable && curIsPre && !chosenIsPre && latestNorm != curNorm {
		// User switched from Pre-release back to Stable channel.
		status = StatusUpdateAvailable
		isRollback = true
	}

	cands, needsChoice := RankCandidateAssets(chosen.Assets, env)
	checksumsURL := findChecksumsURL(chosen.Assets)

	var bestAsset ReleaseAsset
	matchedFmt := FormatUnknown
	if len(cands) > 0 {
		bestAsset = cands[0].Asset
		matchedFmt = cands[0].Format
	}

	htmlOut := strings.TrimSpace(chosen.HTMLURL)
	if htmlOut == "" {
		htmlOut = releasesURL
	}

	res := Result{
		Status:            status,
		Channel:           ch,
		CurrentVersion:    curNorm,
		LatestVersion:     latestNorm,
		Prerelease:        chosenIsPre,
		IsChannelRollback: isRollback,
		ReleaseTitle:      strings.TrimSpace(chosen.Name),
		ReleaseNotes:      strings.TrimSpace(chosen.Body),
		Changelog:         ParseConciseChangelog(chosen.Body, latestNorm, appName),
		PublishedAt:       strings.TrimSpace(chosen.PublishedAt),
		HTMLURL:           htmlOut,
		DownloadURL:       bestAsset.DownloadURL,
		AssetName:         bestAsset.Name,
		AssetSize:         bestAsset.Size,
		MatchedFormat:     matchedFmt,
		Candidates:        cands,
		NeedsAssetChoice:  needsChoice,
		ChecksumsURL:      checksumsURL,
		Env:               env,
		CheckedAt:         nowText,
	}
	if altPre != nil {
		res.AltPrereleaseVersion = NormalizeVersion(altPre.TagName)
		res.AltPrereleaseHTMLURL = altPre.HTMLURL
	}
	return res
}

func fallbackCheckViaHTMLRedirect(
	ctx context.Context,
	client *http.Client,
	htmlLatestURL string,
	curNorm string,
	ch Channel,
	env RuntimeEnv,
	releasesURL string,
	nowText string,
) (Result, bool) {
	noFollow := *client
	noFollow.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, htmlLatestURL, nil)
	if err != nil {
		return Result{}, false
	}
	resp, err := noFollow.Do(req)
	if err != nil {
		return Result{}, false
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	_ = resp.Body.Close()

	loc := resp.Header.Get("Location")
	candidate := loc
	if candidate == "" {
		candidate = string(body)
	}
	m := htmlReleaseTagRe.FindStringSubmatch(candidate)
	if len(m) < 2 {
		return Result{}, false
	}
	latestNorm := NormalizeVersion(m[1])
	status := StatusUpToDate
	if CompareVersions(latestNorm, curNorm) > 0 {
		status = StatusUpdateAvailable
	}
	outURL := loc
	if outURL == "" {
		outURL = releasesURL
	}
	return Result{
		Status:         status,
		Channel:        ch,
		CurrentVersion: curNorm,
		LatestVersion:  latestNorm,
		HTMLURL:        outURL,
		Env:            env,
		CheckedAt:      nowText,
	}, true
}

func findChecksumsURL(assets []ReleaseAsset) string {
	for _, a := range assets {
		low := strings.ToLower(strings.TrimSpace(a.Name))
		if low == "sha256sums.txt" || low == "checksums.txt" || strings.HasSuffix(low, "sha256sums.txt") {
			return a.DownloadURL
		}
	}
	return ""
}

// NormalizeVersion strips leading 'v'/'V' prefixes and surrounding whitespace.
func NormalizeVersion(v string) string {
	s := strings.TrimSpace(v)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	return strings.TrimSpace(s)
}

type semver struct {
	major int
	minor int
	patch int
	pre   string
}

func parseSemver(raw string) semver {
	s := NormalizeVersion(raw)
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	var pre string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	var out semver
	out.pre = pre
	if len(parts) > 0 {
		out.major, _ = strconv.Atoi(parts[0])
	}
	if len(parts) > 1 {
		out.minor, _ = strconv.Atoi(parts[1])
	}
	if len(parts) > 2 {
		out.patch, _ = strconv.Atoi(parts[2])
	}
	return out
}

// CompareVersions compares two SemVer 2.0.0 strings.
// Returns +1 if a > b, -1 if a < b, and 0 if equal.
func CompareVersions(a, b string) int {
	sa := parseSemver(a)
	sb := parseSemver(b)
	if sa.major != sb.major {
		if sa.major > sb.major {
			return 1
		}
		return -1
	}
	if sa.minor != sb.minor {
		if sa.minor > sb.minor {
			return 1
		}
		return -1
	}
	if sa.patch != sb.patch {
		if sa.patch > sb.patch {
			return 1
		}
		return -1
	}
	if sa.pre == sb.pre {
		return 0
	}
	if sa.pre == "" {
		return 1
	}
	if sb.pre == "" {
		return -1
	}
	pa := strings.Split(sa.pre, ".")
	pb := strings.Split(sb.pre, ".")
	n := len(pa)
	if len(pb) < n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		if pa[i] == pb[i] {
			continue
		}
		na, erra := strconv.Atoi(pa[i])
		nb, errb := strconv.Atoi(pb[i])
		switch {
		case erra == nil && errb == nil:
			if na > nb {
				return 1
			}
			return -1
		case erra == nil:
			return -1
		case errb == nil:
			return 1
		default:
			if pa[i] > pb[i] {
				return 1
			}
			return -1
		}
	}
	if len(pa) > len(pb) {
		return 1
	}
	if len(pa) < len(pb) {
		return -1
	}
	return 0
}
