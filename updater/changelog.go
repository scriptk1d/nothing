// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package updater

import (
	"regexp"
	"strings"
)

// ChangelogItem represents one concise, UI-renderable change highlight in a release.
type ChangelogItem struct {
	Section string
	Title   string
	Summary string
}

// ParsedChangelog holds structured, concise release notes ready for a scrollable UI container.
type ParsedChangelog struct {
	Items           []ChangelogItem
	CompareURL      string
	FallbackSummary string
}

var (
	reMDLink       = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	rePRTail       = regexp.MustCompile(`\s+by\s+@[A-Za-z0-9_-]+\s+in\s+https?://\S+$`)
	reCommitURL    = regexp.MustCompile(`https?://github\.com/[^\s)]+/(?:pull|commit|compare)/[^\s)]+`)
	reHeading      = regexp.MustCompile(`^(#{1,4})\s+(.*)$`)
	reBulletPrefix = regexp.MustCompile(`^(?:[-*•+]|\d+\.)\s+(.*)$`)
)

// ParseConciseChangelog transforms raw GitHub Release Markdown into concise, scannable items,
// stripping generic repository/platform boilerplate and extracting the compare URL.
func ParseConciseChangelog(rawBody string, latestVersion string, appName string) ParsedChangelog {
	var out ParsedChangelog
	text := strings.ReplaceAll(strings.TrimSpace(rawBody), "\r\n", "\n")
	if text == "" {
		return out
	}

	appLow := strings.ToLower(strings.TrimSpace(appName))
	verLow := "v" + strings.ToLower(NormalizeVersion(latestVersion))

	lines := strings.Split(text, "\n")
	curSection := ""
	skipSection := false
	var plainParagraphs []string

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		low := strings.ToLower(line)
		if strings.Contains(low, "full changelog") && strings.Contains(low, "http") {
			if idx := strings.Index(line, "http"); idx >= 0 {
				out.CompareURL = strings.TrimRight(strings.TrimSpace(line[idx:]), ")*_` ")
			}
			continue
		}

		if strings.HasPrefix(low, "repository:") && strings.Contains(low, "github.com/") {
			continue
		}
		if strings.HasPrefix(low, "new contributors") || (strings.HasPrefix(low, "* @") && strings.Contains(low, "made their first contribution")) {
			continue
		}

		if m := reHeading.FindStringSubmatch(line); len(m) == 3 {
			hdr := cleanInlineMarkdown(m[2])
			hdrLow := strings.ToLower(hdr)
			if (appLow != "" && (strings.HasPrefix(hdrLow, appLow+" ") || hdrLow == appLow)) || hdrLow == verLow {
				skipSection = false
				continue
			}
			if strings.Contains(hdrLow, "supported platforms") ||
				(strings.Contains(hdrLow, "download") && strings.Contains(hdrLow, "checksum")) ||
				strings.Contains(hdrLow, "attached assets") ||
				strings.Contains(hdrLow, "new contributors") {
				skipSection = true
				continue
			}
			skipSection = false
			if hdrLow == "what's changed" || hdrLow == "whats changed" || hdrLow == "changelog" || hdrLow == "changes" || hdrLow == "highlights" {
				curSection = ""
			} else {
				curSection = truncateRunes(hdr, 48)
			}
			continue
		}

		if skipSection {
			continue
		}

		if bm := reBulletPrefix.FindStringSubmatch(line); len(bm) == 2 {
			item := parseSingleBullet(bm[1], curSection)
			if item.Title != "" || item.Summary != "" {
				out.Items = append(out.Items, item)
			}
			continue
		}

		cleanedPara := cleanInlineMarkdown(line)
		if cleanedPara != "" && !strings.HasPrefix(cleanedPara, "|") && !strings.HasPrefix(cleanedPara, "---") {
			plainParagraphs = append(plainParagraphs, cleanedPara)
		}
	}

	if len(out.Items) == 0 && len(plainParagraphs) > 0 {
		out.FallbackSummary = truncateRunes(strings.Join(plainParagraphs, " "), 320)
	}
	return out
}

func parseSingleBullet(raw string, section string) ChangelogItem {
	line := rePRTail.ReplaceAllString(strings.TrimSpace(raw), "")
	line = reCommitURL.ReplaceAllString(line, "")
	line = strings.TrimSpace(line)
	if line == "" {
		return ChangelogItem{}
	}

	// Bold lead-in "**Title**: summary" or "**Title** - summary"
	if strings.HasPrefix(line, "**") {
		if end := strings.Index(line[2:], "**"); end > 0 {
			title := cleanInlineMarkdown(line[2 : 2+end])
			rest := strings.TrimSpace(line[2+end+2:])
			rest = strings.TrimLeft(rest, ":-–— ")
			return ChangelogItem{
				Section: section,
				Title:   truncateRunes(title, 64),
				Summary: truncateRunes(cleanInlineMarkdown(rest), 200),
			}
		}
	}

	clean := cleanInlineMarkdown(line)
	if idx := strings.Index(clean, ": "); idx > 0 && idx < 48 {
		return ChangelogItem{
			Section: section,
			Title:   truncateRunes(strings.TrimSpace(clean[:idx]), 64),
			Summary: truncateRunes(strings.TrimSpace(clean[idx+2:]), 200),
		}
	}
	return ChangelogItem{
		Section: section,
		Summary: truncateRunes(clean, 220),
	}
}

func cleanInlineMarkdown(s string) string {
	s = reMDLink.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "`", "")
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

func truncateRunes(s string, maxLen int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxLen || maxLen <= 3 {
		return string(r)
	}
	return strings.TrimSpace(string(r[:maxLen-3])) + "..."
}
