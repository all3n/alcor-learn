package english1000h

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var (
	phoSpanPattern        = regexp.MustCompile(`(?is)<span\b[^>]*class="[^"]*\bpho\b[^"]*"[^>]*>(.*?)</span>`)
	speakSpanPattern      = regexp.MustCompile(`(?is)<span\b[^>]*class="[^"]*\bspeak-word-inline\b[^"]*"[^>]*>(?:\s*</span>)?`)
	dataAudioAttrPattern  = regexp.MustCompile(`(?is)data-audio-([a-z0-9-]+)\s*=\s*"([^"]+)"`)
	htmlImgPattern        = regexp.MustCompile(`(?is)<img\b([^>]*)/?>`)
	attrSrcPattern        = regexp.MustCompile(`(?is)\bsrc\s*=\s*"([^"]+)"`)
	attrAltPattern        = regexp.MustCompile(`(?is)\balt\s*=\s*"([^"]*)"`)
	htmlAudioPattern      = regexp.MustCompile(`(?is)<audio\b[^>]*src="([^"]+)"[^>]*>(?:.*?</audio>)?`)
	htmlTablePattern      = regexp.MustCompile(`(?is)<table\b[^>]*>.*?</table>`)
	htmlRowPattern        = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	htmlCellPattern       = regexp.MustCompile(`(?is)<(td|th)\b([^>]*)>(.*?)</(?:td|th)>`)
	colspanPattern        = regexp.MustCompile(`(?is)\bcolspan\s*=\s*"?(\d+)"?`)
	mdImagePattern        = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	htmlTagStripPattern   = regexp.MustCompile(`(?is)<[^>]+>`)
	h1LinePattern         = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	inlineBreakTagPattern = regexp.MustCompile(`(?is)<br\s*/?>`)
	vitepressFencePattern = regexp.MustCompile(`(?m)^:::\s*([a-zA-Z0-9_-]*)(?:\s+(.*))?$`)
)

// ExtractMarkdownTitle extracts a clean plain-text title from raw lesson Markdown.
func ExtractMarkdownTitle(lessonRelPath, rawMD string) string {
	if m := h1LinePattern.FindStringSubmatch(rawMD); len(m) == 2 {
		cleaned := strings.TrimSpace(htmlTagStripPattern.ReplaceAllString(m[1], ""))
		if cleaned != "" {
			return cleaned
		}
	}
	base := path.Base(lessonRelPath)
	return strings.TrimSuffix(base, path.Ext(base))
}

// TransformLessonMarkdown converts upstream VitePress phonetic/audio/table HTML constructs
// into safe GFM Markdown with `alcor-audio://` and `alcor-img://` links for skipHtml rendering.
func TransformLessonMarkdown(lessonRelPath, rawMD string) (string, []AudioClipDTO, []string) {
	text := strings.ReplaceAll(rawMD, "\r\n", "\n")

	audioSeen := map[string]bool{}
	audios := make([]AudioClipDTO, 0, 12)
	imageSeen := map[string]bool{}
	images := make([]string, 0, 8)

	addAudio := func(label, accent, resolvedPath string) {
		key := accent + "::" + resolvedPath
		if resolvedPath == "" || audioSeen[key] {
			return
		}
		audioSeen[key] = true
		audios = append(audios, AudioClipDTO{
			Label:     label,
			Accent:    accent,
			AssetPath: resolvedPath,
		})
	}

	addImage := func(resolvedPath string) {
		if resolvedPath == "" || imageSeen[resolvedPath] {
			return
		}
		imageSeen[resolvedPath] = true
		images = append(images, resolvedPath)
	}

	// 1. Convert <span class="pho...">...</span> into safe inline code pill `⟦...⟧`.
	text = phoSpanPattern.ReplaceAllStringFunc(text, func(m string) string {
		sub := phoSpanPattern.FindStringSubmatch(m)
		if len(sub) < 2 {
			return ""
		}
		inner := strings.TrimSpace(htmlTagStripPattern.ReplaceAllString(sub[1], ""))
		inner = strings.ReplaceAll(inner, "`", "")
		if inner == "" {
			return ""
		}
		return "`⟦" + inner + "⟧`"
	})

	// 2. Convert <span class="speak-word-inline" data-audio-...="..."></span> into safe clickable audio links.
	text = speakSpanPattern.ReplaceAllStringFunc(text, func(m string) string {
		matches := dataAudioAttrPattern.FindAllStringSubmatch(m, -1)
		if len(matches) == 0 {
			return ""
		}
		links := make([]string, 0, len(matches))
		for _, pair := range matches {
			if len(pair) < 3 {
				continue
			}
			accentKey := strings.ToLower(strings.ReplaceAll(pair[1], "-", "_"))
			resolved := resolveLessonAssetPath(lessonRelPath, pair[2])
			if resolved == "" {
				continue
			}
			label := audioLabelForAccent(accentKey)
			addAudio(label, accentKey, resolved)
			links = append(links, fmt.Sprintf("[🔊 %s](alcor-audio://%s)", label, resolved))
		}
		if len(links) == 0 {
			return ""
		}
		return " " + strings.Join(links, " ")
	})

	// 3. Convert inline <audio src="..."> tags cleanly.
	text = htmlAudioPattern.ReplaceAllStringFunc(text, func(m string) string {
		sub := htmlAudioPattern.FindStringSubmatch(m)
		if len(sub) < 2 {
			return ""
		}
		resolved := resolveLessonAssetPath(lessonRelPath, sub[1])
		if resolved == "" {
			return ""
		}
		addAudio("原声音频", "other", resolved)
		return fmt.Sprintf("\n\n[🔊 播放原声音频](alcor-audio://%s)\n\n", resolved)
	})

	// 4. Convert HTML <img> tags and local Markdown image paths into alcor-img:// links.
	text = htmlImgPattern.ReplaceAllStringFunc(text, func(m string) string {
		srcM := attrSrcPattern.FindStringSubmatch(m)
		if len(srcM) < 2 {
			return ""
		}
		alt := ""
		if altM := attrAltPattern.FindStringSubmatch(m); len(altM) >= 2 {
			alt = strings.TrimSpace(altM[1])
		}
		if resolved := resolveLessonAssetPath(lessonRelPath, srcM[1]); resolved != "" {
			addImage(resolved)
			return fmt.Sprintf("\n![%s](alcor-img://%s)\n", alt, resolved)
		}
		return ""
	})

	text = mdImagePattern.ReplaceAllStringFunc(text, func(m string) string {
		sub := mdImagePattern.FindStringSubmatch(m)
		if len(sub) < 3 {
			return m
		}
		alt := strings.TrimSpace(sub[1])
		rawTarget := strings.TrimSpace(sub[2])
		if strings.HasPrefix(strings.ToLower(rawTarget), "http://") || strings.HasPrefix(strings.ToLower(rawTarget), "https://") {
			return m
		}
		if resolved := resolveLessonAssetPath(lessonRelPath, rawTarget); resolved != "" {
			addImage(resolved)
			return fmt.Sprintf("![%s](alcor-img://%s)", alt, resolved)
		}
		return alt
	})

	// 5. Convert HTML <table>...</table> blocks into GFM pipe tables while preserving phonetic code pills and audio links.
	text = htmlTablePattern.ReplaceAllStringFunc(text, func(tbl string) string {
		converted := convertHTMLTableToGFM(tbl)
		if converted == "" {
			return ""
		}
		return "\n\n" + converted + "\n\n"
	})

	// 6. Clean up VitePress ::: tip/warning fences and stray <br>.
	text = inlineBreakTagPattern.ReplaceAllString(text, "  \n")
	text = vitepressFencePattern.ReplaceAllStringFunc(text, func(line string) string {
		m := vitepressFencePattern.FindStringSubmatch(line)
		if len(m) < 2 || strings.TrimSpace(m[1]) == "" {
			return ""
		}
		title := strings.TrimSpace(m[2])
		if title == "" {
			title = strings.ToUpper(strings.TrimSpace(m[1]))
		}
		return "> **" + title + "**"
	})

	return strings.TrimSpace(text), audios, images
}

func audioLabelForAccent(accent string) string {
	switch accent {
	case "us_male":
		return "美男"
	case "us_female":
		return "美女"
	case "uk_male":
		return "英男"
	case "uk_female":
		return "英女"
	default:
		return "原声"
	}
}

func resolveLessonAssetPath(lessonRelPath, rawAsset string) string {
	trimmed := strings.TrimSpace(rawAsset)
	if trimmed == "" || strings.ContainsRune(trimmed, '\\') || strings.ContainsRune(trimmed, '\x00') {
		return ""
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:") || strings.HasPrefix(lower, "javascript:") {
		return ""
	}
	trimmed = strings.SplitN(trimmed, "?", 2)[0]
	trimmed = strings.SplitN(trimmed, "#", 2)[0]

	var candidate string
	if strings.HasPrefix(trimmed, "/") {
		rel := strings.TrimLeft(trimmed, "/")
		if strings.HasPrefix(lessonRelPath, "1000-hours/") &&
			(strings.HasPrefix(rel, "images/") || strings.HasPrefix(rel, "audios/")) {
			candidate = path.Join("1000-hours", "public", rel)
		} else if strings.HasPrefix(rel, "1000-hours/") || strings.HasPrefix(rel, "book/") || strings.HasPrefix(rel, "new-edition-drafts/") {
			candidate = rel
		} else {
			return ""
		}
	} else {
		baseDir := path.Dir(lessonRelPath)
		candidate = path.Clean(path.Join(baseDir, trimmed))
	}

	if candidate == "." || candidate == ".." || strings.HasPrefix(candidate, "../") || strings.HasPrefix(candidate, "/") {
		return ""
	}
	if !isAllowedAssetExt(candidate) {
		return ""
	}
	return candidate
}

func convertHTMLTableToGFM(tableHTML string) string {
	rowMatches := htmlRowPattern.FindAllStringSubmatch(tableHTML, -1)
	if len(rowMatches) == 0 {
		return ""
	}
	rows := make([][]string, 0, len(rowMatches))
	maxCols := 0
	for _, rm := range rowMatches {
		if len(rm) < 2 {
			continue
		}
		cellMatches := htmlCellPattern.FindAllStringSubmatch(rm[1], -1)
		if len(cellMatches) == 0 {
			continue
		}
		row := make([]string, 0, len(cellMatches))
		for _, cm := range cellMatches {
			if len(cm) < 4 {
				continue
			}
			attrs := cm[2]
			rawCell := cm[3]
			clean := cleanTableCellText(rawCell)
			row = append(row, clean)

			span := 1
			if spM := colspanPattern.FindStringSubmatch(attrs); len(spM) >= 2 {
				if v, err := strconv.Atoi(spM[1]); err == nil && v > 1 && v <= 8 {
					span = v
				}
			}
			for k := 1; k < span; k++ {
				row = append(row, "")
			}
		}
		if len(row) > maxCols {
			maxCols = len(row)
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 || maxCols == 0 {
		return ""
	}
	for i := range rows {
		for len(rows[i]) < maxCols {
			rows[i] = append(rows[i], "")
		}
	}

	var b strings.Builder
	writeRow := func(cells []string) {
		b.WriteString("| ")
		b.WriteString(strings.Join(cells, " | "))
		b.WriteString(" |\n")
	}

	writeRow(rows[0])
	sep := make([]string, maxCols)
	for i := range sep {
		sep[i] = "---"
	}
	writeRow(sep)
	for _, row := range rows[1:] {
		writeRow(row)
	}
	return strings.TrimSpace(b.String())
}

func cleanTableCellText(raw string) string {
	s := strings.ReplaceAll(raw, "<b>", "**")
	s = strings.ReplaceAll(s, "</b>", "**")
	s = strings.ReplaceAll(s, "<strong>", "**")
	s = strings.ReplaceAll(s, "</strong>", "**")
	s = inlineBreakTagPattern.ReplaceAllString(s, " ")
	s = htmlTagStripPattern.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}
