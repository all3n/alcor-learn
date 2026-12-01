package language

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

const (
	maxImportBatchItems = 10000
	defaultImportLimit  = 2000
	maxXLSXEntries      = 64
	maxXLSXXMLBytes     = 32 << 20 // 32 MiB decompressed XML limit against zip bombs
	maxUploadFileBytes  = 15 << 20 // 15 MiB raw upload / remote download limit
)

// ErrLegacyXLSFormat rejects binary BIFF8 .xls files with conversion guidance.
var ErrLegacyXLSFormat = errs.ErrValidation.WithMessage("检测到旧版二进制 .xls 文件，请另存为 .xlsx、.csv 或 .txt 后导入（lilinji/English 仓库中绝大多数词书均为 .xlsx 与 .txt 格式，可直接导入）")

// ErrEmptyImportPayload rejects empty or unparseable import payloads.
var ErrEmptyImportPayload = errs.ErrValidation.WithMessage("未解析到有效词条，请检查文件格式或内容（至少需包含单词与释义）")

// ParsedVocabRow represents one normalized dictionary entry extracted from an imported dataset.
type ParsedVocabRow struct {
	Term         string   `json:"term"`
	Phonetic     string   `json:"phonetic"`
	PartOfSpeech string   `json:"part_of_speech"`
	Meaning      string   `json:"meaning"`
	Example      string   `json:"example"`
	Topic        string   `json:"topic"`
	Tags         []string `json:"tags"`
}

// DatasetParseOptions controls row slicing and format hints during dataset parsing.
type DatasetParseOptions struct {
	Format string
	Offset int
	Limit  int
}

// DatasetParseResult holds extracted items and skipped (e.g. untranslated) row count.
type DatasetParseResult struct {
	Format       string
	Items        []ParsedVocabRow
	SkippedCount int
}

var (
	ole2Magic = []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}
	zipMagic  = []byte{0x50, 0x4b, 0x03, 0x04}

	// Matches lilinji/English .txt lines like: "cart n.手推车..." or "take off phr.起飞..."
	txtPOSLineRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9\s'’./-]{0,60}?)\s+((?:n|v|vt|vi|adj|adv|prep|conj|pron|num|art|int|interj|aux|abbr|phr|pl|modal)\.\s*.*)$`)
	// Matches "[phonetic]" inside a text line: "abandon [əˈbændən] vt. 放弃"
	txtPhoneticLineRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9\s'’./-]{0,60}?)\s+(\[[^\]]+\]|/[^/]+/)\s+(.+)$`)
	// Extracts leading English POS prefixes from definition lines (e.g. "n. 放任\nvt. 放弃").
	leadingPOSRe = regexp.MustCompile(`(?m)^\s*([a-zA-Z]{1,6}\.)`)
)

// ParseDatasetBytes auto-detects and parses .xlsx (lilinji/English), .txt (lilinji/English),
// OpenRussian .csv/.tsv (Badestrand/russian-dictionary), JSON arrays, or generic CSV/TSV/pipe text.
func ParseDatasetBytes(filename string, raw []byte, opts DatasetParseOptions) (*DatasetParseResult, error) {
	if len(raw) == 0 {
		return nil, ErrEmptyImportPayload
	}
	if int64(len(raw)) > maxUploadFileBytes {
		return nil, errs.ErrValidation.WithMessage("词表文件超过 15 MiB 大小限制")
	}
	if bytes.HasPrefix(raw, ole2Magic) || strings.EqualFold(filepath.Ext(filename), ".xls") && !bytes.HasPrefix(raw, zipMagic) && !isLikelyText(raw) {
		return nil, ErrLegacyXLSFormat
	}

	limit := opts.Limit
	if limit <= 0 {
		limit = defaultImportLimit
	}
	if limit > maxImportBatchItems {
		limit = maxImportBatchItems
	}
	offset := opts.Offset
	if offset < 0 {
		offset = 0
	}
	opts.Limit = limit
	opts.Offset = offset

	ext := strings.ToLower(filepath.Ext(filename))
	if bytes.HasPrefix(raw, zipMagic) || ext == ".xlsx" || strings.EqualFold(opts.Format, "xlsx") {
		return parseLilinjiXLSX(raw, opts)
	}

	text, err := decodeTextBytes(raw)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, ErrEmptyImportPayload
	}
	if strings.HasPrefix(trimmed, "[") {
		return parseJSONVocabText(trimmed, opts)
	}
	if isOpenRussianHeader(trimmed) || strings.EqualFold(opts.Format, "openrussian") {
		return parseOpenRussianText(trimmed, opts)
	}
	return parseDelimitedOrTXT(trimmed, opts)
}

func isLikelyText(b []byte) bool {
	sample := b
	if len(sample) > 512 {
		sample = sample[:512]
	}
	return !bytes.ContainsRune(sample, 0)
}

func decodeTextBytes(raw []byte) (string, error) {
	raw = bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}) // UTF-8 BOM
	if utf8.Valid(raw) {
		return string(raw), nil
	}
	decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(raw)
	if err == nil && utf8.Valid(decoded) {
		return string(decoded), nil
	}
	return "", errs.ErrValidation.WithMessage("词表文本编码无法识别，请使用 UTF-8 或 GB18030 编码")
}

// ---- OOXML .xlsx parser (lilinji/English compatible) ----

type xlsxSST struct {
	Items []xlsxSI `xml:"si"`
}

type xlsxSI struct {
	Text string    `xml:"t"`
	Runs []xlsxRun `xml:"r"`
}

type xlsxRun struct {
	Text string `xml:"t"`
}

func (si xlsxSI) plain() string {
	if len(si.Runs) == 0 {
		return si.Text
	}
	var sb strings.Builder
	sb.WriteString(si.Text)
	for _, r := range si.Runs {
		sb.WriteString(r.Text)
	}
	return sb.String()
}

type xlsxWorksheet struct {
	Rows []xlsxRow `xml:"sheetData>row"`
}

type xlsxRow struct {
	Cells []xlsxCell `xml:"c"`
}

type xlsxCell struct {
	Ref    string `xml:"r,attr"`
	Type   string `xml:"t,attr"`
	Value  string `xml:"v"`
	Inline xlsxSI `xml:"is"`
}

func parseLilinjiXLSX(raw []byte, opts DatasetParseOptions) (*DatasetParseResult, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, errs.ErrValidation.WithMessage("无效的 .xlsx 文件压缩结构")
	}
	if len(zr.File) > maxXLSXEntries {
		return nil, errs.ErrValidation.WithMessage(".xlsx 内部文件条目过多，拒绝解析")
	}

	var shared []string
	var sheetFile *zip.File
	for _, f := range zr.File {
		name := filepath.ToSlash(f.Name)
		switch {
		case name == "xl/sharedStrings.xml":
			xmlBytes, err := readZipEntryBounded(f, maxXLSXXMLBytes)
			if err != nil {
				return nil, err
			}
			var sst xlsxSST
			if err := xml.Unmarshal(xmlBytes, &sst); err != nil {
				return nil, errs.ErrValidation.WithMessage("解析 .xlsx 共享字符串表失败")
			}
			shared = make([]string, len(sst.Items))
			for i, item := range sst.Items {
				shared[i] = item.plain()
			}
		case sheetFile == nil && strings.HasPrefix(name, "xl/worksheets/sheet") && strings.HasSuffix(name, ".xml"):
			sheetFile = f
		}
	}
	if sheetFile == nil {
		return nil, errs.ErrValidation.WithMessage(".xlsx 中未找到工作表数据")
	}
	sheetBytes, err := readZipEntryBounded(sheetFile, maxXLSXXMLBytes)
	if err != nil {
		return nil, err
	}
	var ws xlsxWorksheet
	if err := xml.Unmarshal(sheetBytes, &ws); err != nil {
		return nil, errs.ErrValidation.WithMessage("解析 .xlsx 工作表 XML 失败")
	}
	if len(ws.Rows) == 0 {
		return nil, ErrEmptyImportPayload
	}

	rows := make([][]string, 0, len(ws.Rows))
	for _, r := range ws.Rows {
		rowSlice := decodeXLSXRow(r, shared)
		if isAllEmpty(rowSlice) {
			continue
		}
		rows = append(rows, rowSlice)
	}
	if len(rows) == 0 {
		return nil, ErrEmptyImportPayload
	}
	return mapTabularRowsToVocab("lilinji_xlsx", rows, opts)
}

func readZipEntryBounded(f *zip.File, maxBytes int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, errs.ErrValidation.WithMessage("读取 .xlsx 内部数据失败")
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
	if err != nil {
		return nil, errs.ErrValidation.WithMessage("读取 .xlsx 内容失败")
	}
	if int64(len(data)) > maxBytes {
		return nil, errs.ErrValidation.WithMessage(".xlsx 解压内容超出安全上限 (32 MiB)")
	}
	return data, nil
}

func decodeXLSXRow(r xlsxRow, shared []string) []string {
	var out []string
	for idx, c := range r.Cells {
		col := excelColIndex(c.Ref)
		if col < 0 {
			col = idx
		}
		if col > 32 {
			continue
		}
		for len(out) <= col {
			out = append(out, "")
		}
		var val string
		switch c.Type {
		case "s":
			if n, err := strconv.Atoi(strings.TrimSpace(c.Value)); err == nil && n >= 0 && n < len(shared) {
				val = shared[n]
			}
		case "inlineStr":
			val = c.Inline.plain()
		default:
			val = c.Value
		}
		out[col] = strings.TrimSpace(val)
	}
	return out
}

func excelColIndex(ref string) int {
	if ref == "" {
		return -1
	}
	col := 0
	letters := 0
	for _, ch := range ref {
		if ch >= 'A' && ch <= 'Z' {
			col = col*26 + int(ch-'A'+1)
			letters++
		} else if ch >= 'a' && ch <= 'z' {
			col = col*26 + int(ch-'a'+1)
			letters++
		} else {
			break
		}
	}
	if letters == 0 {
		return -1
	}
	return col - 1
}

type columnMapping struct {
	hasHeader   bool
	termCol     int
	ukPhonCol   int
	usPhonCol   int
	phoneticCol int
	posCol      int
	meaningCol  int
	exampleCol  int
	topicCol    int
	tagsCol     int
}

func detectTabularColumns(first []string) columnMapping {
	m := columnMapping{
		termCol: -1, ukPhonCol: -1, usPhonCol: -1, phoneticCol: -1,
		posCol: -1, meaningCol: -1, exampleCol: -1, topicCol: -1, tagsCol: -1,
	}
	for i, cell := range first {
		h := strings.ToLower(strings.TrimSpace(cell))
		switch h {
		case "单词", "词汇", "词条", "英文", "word", "term", "headword":
			m.termCol = i
			m.hasHeader = true
		case "英音", "英式音标", "uk", "uk_phonetic", "phonetic_uk":
			m.ukPhonCol = i
			m.hasHeader = true
		case "美音", "美式音标", "us", "us_phonetic", "phonetic_us":
			m.usPhonCol = i
			m.hasHeader = true
		case "音标", "注音", "重音", "读音", "phonetic", "ipa", "pronunciation":
			m.phoneticCol = i
			m.hasHeader = true
		case "词性", "pos", "part_of_speech":
			m.posCol = i
			m.hasHeader = true
		case "释义", "中文", "中文释义", "词义", "意思", "翻译", "meaning", "definition", "translation":
			m.meaningCol = i
			m.hasHeader = true
		case "例句", "双语例句", "example", "sentence", "examples":
			m.exampleCol = i
			m.hasHeader = true
		case "主题", "分类", "topic", "category":
			m.topicCol = i
			m.hasHeader = true
		case "标签", "tags", "tag":
			m.tagsCol = i
			m.hasHeader = true
		}
	}
	if m.hasHeader {
		if m.termCol < 0 {
			m.termCol = 0
		}
		if m.meaningCol < 0 && len(first) >= 2 {
			m.meaningCol = len(first) - 1
		}
		return m
	}

	// Positional fallback when there is no header row
	m.termCol = 0
	switch len(first) {
	case 2:
		m.meaningCol = 1
	case 3:
		if looksLikePhonetic(first[1]) {
			m.phoneticCol = 1
			m.meaningCol = 2
		} else {
			m.posCol = 1
			m.meaningCol = 2
		}
	case 4:
		if looksLikePhonetic(first[1]) && looksLikePhonetic(first[2]) {
			m.ukPhonCol = 1
			m.usPhonCol = 2
			m.meaningCol = 3
		} else {
			m.phoneticCol = 1
			m.posCol = 2
			m.meaningCol = 3
		}
	default:
		if len(first) >= 5 {
			m.phoneticCol = 1
			m.posCol = 2
			m.meaningCol = 3
			m.exampleCol = 4
			if len(first) >= 6 {
				m.tagsCol = 5
			}
		}
	}
	return m
}

func looksLikePhonetic(s string) bool {
	s = strings.TrimSpace(s)
	return (strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]")) ||
		(strings.HasPrefix(s, "/") && strings.HasSuffix(s, "/"))
}

func mapTabularRowsToVocab(format string, rows [][]string, opts DatasetParseOptions) (*DatasetParseResult, error) {
	cm := detectTabularColumns(rows[0])
	start := 0
	if cm.hasHeader {
		start = 1
	}
	res := &DatasetParseResult{Format: format, Items: make([]ParsedVocabRow, 0, min(len(rows), opts.Limit))}
	validIdx := 0
	for i := start; i < len(rows); i++ {
		r := rows[i]
		term := cellAt(r, cm.termCol)
		meaning := cellAt(r, cm.meaningCol)
		if term == "" || meaning == "" {
			res.SkippedCount++
			continue
		}
		if validIdx < opts.Offset {
			validIdx++
			continue
		}
		if len(res.Items) >= opts.Limit {
			break
		}
		validIdx++

		phon := cellAt(r, cm.phoneticCol)
		if phon == "" {
			phon = mergeUKUSPhonetic(cellAt(r, cm.ukPhonCol), cellAt(r, cm.usPhonCol))
		}
		pos := cellAt(r, cm.posCol)
		if pos == "" {
			pos = extractPOSPrefix(meaning)
		}
		cleanMeaning := normalizeMultilineMeaning(meaning)
		var tags []string
		if rawTags := cellAt(r, cm.tagsCol); rawTags != "" {
			tags = NormalizeTags([]string{rawTags})
		}
		res.Items = append(res.Items, sanitizeParsedRow(ParsedVocabRow{
			Term:         term,
			Phonetic:     phon,
			PartOfSpeech: pos,
			Meaning:      cleanMeaning,
			Example:      cellAt(r, cm.exampleCol),
			Topic:        cellAt(r, cm.topicCol),
			Tags:         tags,
		}))
	}
	if len(res.Items) == 0 {
		return nil, ErrEmptyImportPayload
	}
	return res, nil
}

func mergeUKUSPhonetic(uk, us string) string {
	uk = strings.TrimSpace(uk)
	us = strings.TrimSpace(us)
	if uk == "" {
		return us
	}
	if us == "" || uk == us {
		return uk
	}
	return fmt.Sprintf("美 %s · 英 %s", us, uk)
}

func extractPOSPrefix(meaning string) string {
	matches := leadingPOSRe.FindAllStringSubmatch(meaning, 4)
	if len(matches) == 0 {
		return ""
	}
	seen := map[string]bool{}
	parts := make([]string, 0, len(matches))
	for _, m := range matches {
		p := strings.ToLower(strings.TrimSpace(m[1]))
		if p != "" && !seen[p] {
			seen[p] = true
			parts = append(parts, p)
		}
	}
	return truncateRunes(strings.Join(parts, "/"), 32)
}

func normalizeMultilineMeaning(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, l := range lines {
		if l = strings.TrimSpace(l); l != "" {
			cleaned = append(cleaned, l)
		}
	}
	return strings.Join(cleaned, "；")
}

// ---- Badestrand/russian-dictionary (OpenRussian) TSV/CSV parser ----

func isOpenRussianHeader(text string) bool {
	firstLine := text
	if idx := strings.IndexByte(text, '\n'); idx >= 0 {
		firstLine = text[:idx]
	}
	lower := strings.ToLower(strings.TrimSpace(firstLine))
	return strings.Contains(lower, "bare") &&
		(strings.Contains(lower, "translations_en") || strings.Contains(lower, "translations_de"))
}

func parseOpenRussianText(text string, opts DatasetParseOptions) (*DatasetParseResult, error) {
	firstLine := text
	if idx := strings.IndexByte(text, '\n'); idx >= 0 {
		firstLine = text[:idx]
	}
	delim := '\t'
	if strings.Count(firstLine, "\t") == 0 && strings.Count(firstLine, ",") > 0 {
		delim = ','
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = delim
	r.LazyQuotes = true
	r.FieldsPerRecord = -1

	headers, err := r.Read()
	if err != nil {
		return nil, ErrEmptyImportPayload
	}
	colIdx := make(map[string]int, len(headers))
	for i, h := range headers {
		colIdx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(rec []string, name string) string {
		if idx, ok := colIdx[name]; ok && idx >= 0 && idx < len(rec) {
			return strings.TrimSpace(rec[idx])
		}
		return ""
	}

	_, hasGender := colIdx["gender"]
	_, hasAspect := colIdx["aspect"]
	_, hasDeclM := colIdx["decl_m_nom"]
	_, hasComp := colIdx["comparative"]

	res := &DatasetParseResult{
		Format: "openrussian",
		Items:  make([]ParsedVocabRow, 0, min(512, opts.Limit)),
	}
	validIdx := 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		bare := strings.TrimPrefix(get(rec, "bare"), "*")
		meaning := get(rec, "translations_en")
		if meaning == "" {
			meaning = get(rec, "translations_de")
		}
		if bare == "" || meaning == "" {
			res.SkippedCount++
			continue
		}
		if validIdx < opts.Offset {
			validIdx++
			continue
		}
		if len(res.Items) >= opts.Limit {
			break
		}
		validIdx++

		accented := convertRussianStress(get(rec, "accented"))
		if accented == "" {
			accented = bare
		}

		var pos, example, topic string
		var tags []string
		switch {
		case hasGender:
			pos = formatRussianNounPOS(get(rec, "gender"), get(rec, "animate"), get(rec, "indeclinable"))
			example = formatRussianNounDeclension(get, rec)
			topic = "俄语名词"
			tags = []string{"OpenRussian", "俄语名词"}
		case hasAspect:
			pos = formatRussianVerbPOS(get(rec, "aspect"))
			example = formatRussianVerbConjugation(get, rec)
			topic = "俄语动词"
			tags = []string{"OpenRussian", "俄语动词"}
		case hasDeclM || hasComp:
			pos = "прил."
			example = formatRussianAdjForms(get, rec)
			topic = "俄语形容词"
			tags = []string{"OpenRussian", "俄语形容词"}
		default:
			if t := get(rec, "type"); t != "" {
				pos = t
			} else {
				pos = "проч."
			}
			topic = "俄语常用词"
			tags = []string{"OpenRussian"}
		}
		if lvl := strings.ToUpper(get(rec, "level")); lvl != "" {
			tags = append(tags, lvl)
		}

		res.Items = append(res.Items, sanitizeParsedRow(ParsedVocabRow{
			Term:         bare,
			Phonetic:     accented,
			PartOfSpeech: pos,
			Meaning:      meaning,
			Example:      example,
			Topic:        topic,
			Tags:         NormalizeTags(tags),
		}))
	}
	if len(res.Items) == 0 {
		return nil, ErrEmptyImportPayload
	}
	return res, nil
}

// convertRussianStress replaces OpenRussian's ASCII apostrophe stress mark (челове'к)
// with Unicode combining acute accent U+0301 (челове́к).
func convertRussianStress(s string) string {
	s = strings.TrimSpace(strings.TrimPrefix(s, "*"))
	if s == "" || !strings.ContainsRune(s, '\'') {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s) + 4)
	var prev rune
	for _, r := range s {
		if r == '\'' && prev != 0 && unicode.IsLetter(prev) {
			sb.WriteRune('\u0301')
		} else {
			sb.WriteRune(r)
		}
		prev = r
	}
	return sb.String()
}

func formatRussianNounPOS(gender, animate, indecl string) string {
	var g string
	switch gender {
	case "m":
		g = "м.р."
	case "f":
		g = "ж.р."
	case "n":
		g = "ср.р."
	case "pl":
		g = "мн.ч."
	case "both":
		g = "общ.р."
	}
	parts := []string{"сущ."}
	if g != "" {
		parts = append(parts, g)
	}
	if animate == "1" {
		parts = append(parts, "одуш.")
	} else if indecl == "1" {
		parts = append(parts, "нескл.")
	}
	if len(parts) == 1 {
		return "сущ."
	}
	return fmt.Sprintf("сущ. (%s)", strings.Join(parts[1:], " "))
}

func formatRussianNounDeclension(get func([]string, string) string, rec []string) string {
	if get(rec, "indeclinable") == "1" {
		return "不变格名词 (несклоняемое)"
	}
	var sg []string
	if v := convertRussianStress(get(rec, "sg_gen")); v != "" {
		sg = append(sg, "二格 "+v)
	}
	if v := convertRussianStress(get(rec, "sg_acc")); v != "" {
		sg = append(sg, "四格 "+v)
	}
	if v := convertRussianStress(get(rec, "sg_prep")); v != "" {
		sg = append(sg, "六格 "+v)
	}
	var out []string
	if len(sg) > 0 {
		out = append(out, "变格："+strings.Join(sg, " · "))
	}
	if plNom := convertRussianStress(get(rec, "pl_nom")); plNom != "" {
		plStr := "复数 " + plNom
		if plGen := convertRussianStress(get(rec, "pl_gen")); plGen != "" {
			plStr += " (二格 " + plGen + ")"
		}
		out = append(out, plStr)
	}
	return strings.Join(out, " | ")
}

func formatRussianVerbPOS(aspect string) string {
	switch strings.ToLower(aspect) {
	case "imperfective":
		return "гл. (несов.)"
	case "perfective":
		return "гл. (сов.)"
	case "both":
		return "гл. (сов./несов.)"
	default:
		return "гл."
	}
}

func formatRussianVerbConjugation(get func([]string, string) string, rec []string) string {
	var chunks []string
	if p := strings.ReplaceAll(get(rec, "partner"), ";", " / "); p != "" {
		chunks = append(chunks, "体配对："+p)
	}
	var conj []string
	if sg1 := convertRussianStress(get(rec, "presfut_sg1")); sg1 != "" {
		conj = append(conj, "я "+sg1)
	}
	if sg2 := convertRussianStress(get(rec, "presfut_sg2")); sg2 != "" {
		conj = append(conj, "ты "+sg2)
	}
	if pl3 := convertRussianStress(get(rec, "presfut_pl3")); pl3 != "" {
		conj = append(conj, "они "+pl3)
	}
	if len(conj) > 0 {
		chunks = append(chunks, "变位："+strings.Join(conj, ", "))
	}
	if pm := convertRussianStress(get(rec, "past_m")); pm != "" {
		past := pm
		if pf := convertRussianStress(get(rec, "past_f")); pf != "" {
			past += " / " + pf
		}
		chunks = append(chunks, "过去时："+past)
	}
	return strings.Join(chunks, " | ")
}

func formatRussianAdjForms(get func([]string, string) string, rec []string) string {
	var forms []string
	for _, pair := range [][2]string{
		{"decl_m_nom", "阳"},
		{"decl_f_nom", "阴"},
		{"decl_n_nom", "中"},
		{"decl_pl_nom", "复"},
	} {
		if v := convertRussianStress(get(rec, pair[0])); v != "" {
			forms = append(forms, fmt.Sprintf("%s (%s)", v, pair[1]))
		}
	}
	var chunks []string
	if len(forms) > 0 {
		chunks = append(chunks, "词形："+strings.Join(forms, " / "))
	}
	if comp := convertRussianStress(get(rec, "comparative")); comp != "" {
		chunks = append(chunks, "比较级："+comp)
	}
	return strings.Join(chunks, " | ")
}

// ---- .txt / TSV / CSV / pipe / JSON parsers ----

func parseJSONVocabText(text string, opts DatasetParseOptions) (*DatasetParseResult, error) {
	var rawItems []ParsedVocabRow
	if err := json.Unmarshal([]byte(text), &rawItems); err != nil {
		return nil, errs.ErrValidation.WithMessage("JSON 词表格式解析失败")
	}
	res := &DatasetParseResult{Format: "json", Items: make([]ParsedVocabRow, 0, min(len(rawItems), opts.Limit))}
	validIdx := 0
	for _, item := range rawItems {
		if strings.TrimSpace(item.Term) == "" || strings.TrimSpace(item.Meaning) == "" {
			res.SkippedCount++
			continue
		}
		if validIdx < opts.Offset {
			validIdx++
			continue
		}
		if len(res.Items) >= opts.Limit {
			break
		}
		validIdx++
		res.Items = append(res.Items, sanitizeParsedRow(item))
	}
	if len(res.Items) == 0 {
		return nil, ErrEmptyImportPayload
	}
	return res, nil
}

func parseDelimitedOrTXT(text string, opts DatasetParseOptions) (*DatasetParseResult, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var nonEmpty []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		nonEmpty = append(nonEmpty, l)
	}
	if len(nonEmpty) == 0 {
		return nil, ErrEmptyImportPayload
	}

	// Check if lines match lilinji/English .txt format ("word pos.meaning" without tabs/pipes)
	sampleLine := nonEmpty[0]
	if !strings.Contains(sampleLine, "\t") && !strings.Contains(sampleLine, "|") {
		if txtPOSLineRe.MatchString(sampleLine) || txtPhoneticLineRe.MatchString(sampleLine) {
			return parseLilinjiTXTLines(nonEmpty, opts)
		}
		if strings.Contains(sampleLine, ",") {
			r := csv.NewReader(strings.NewReader(strings.Join(nonEmpty, "\n")))
			r.LazyQuotes = true
			r.FieldsPerRecord = -1
			if csvRows, err := r.ReadAll(); err == nil && len(csvRows) > 0 && len(csvRows[0]) >= 2 {
				return mapTabularRowsToVocab("csv", csvRows, opts)
			}
		}
	}

	// Tab or pipe separated rows, with fallback per-line to lilinji .txt regex
	delim := "\t"
	if !strings.Contains(sampleLine, "\t") && strings.Contains(sampleLine, "|") {
		delim = "|"
	}
	if strings.Contains(sampleLine, delim) {
		rows := make([][]string, 0, len(nonEmpty))
		for _, l := range nonEmpty {
			parts := strings.Split(l, delim)
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			rows = append(rows, parts)
		}
		return mapTabularRowsToVocab("delimited", rows, opts)
	}

	return parseLilinjiTXTLines(nonEmpty, opts)
}

func parseLilinjiTXTLines(lines []string, opts DatasetParseOptions) (*DatasetParseResult, error) {
	res := &DatasetParseResult{Format: "lilinji_txt", Items: make([]ParsedVocabRow, 0, min(len(lines), opts.Limit))}
	validIdx := 0
	for _, line := range lines {
		var row ParsedVocabRow
		if m := txtPhoneticLineRe.FindStringSubmatch(line); len(m) == 4 {
			row.Term = strings.TrimSpace(m[1])
			row.Phonetic = strings.TrimSpace(m[2])
			row.Meaning = strings.TrimSpace(m[3])
			row.PartOfSpeech = extractPOSPrefix(row.Meaning)
		} else if m := txtPOSLineRe.FindStringSubmatch(line); len(m) == 3 {
			row.Term = strings.TrimSpace(m[1])
			row.Meaning = strings.TrimSpace(m[2])
			row.PartOfSpeech = extractPOSPrefix(row.Meaning)
		} else if idx := strings.IndexAny(line, " \t"); idx > 0 {
			row.Term = strings.TrimSpace(line[:idx])
			row.Meaning = strings.TrimSpace(line[idx:])
			row.PartOfSpeech = extractPOSPrefix(row.Meaning)
		}
		if row.Term == "" || row.Meaning == "" {
			res.SkippedCount++
			continue
		}
		if validIdx < opts.Offset {
			validIdx++
			continue
		}
		if len(res.Items) >= opts.Limit {
			break
		}
		validIdx++
		res.Items = append(res.Items, sanitizeParsedRow(row))
	}
	if len(res.Items) == 0 {
		return nil, ErrEmptyImportPayload
	}
	return res, nil
}

func sanitizeParsedRow(r ParsedVocabRow) ParsedVocabRow {
	pos := r.PartOfSpeech
	if pos == "" {
		pos = extractPOSPrefix(r.Meaning)
	}
	return ParsedVocabRow{
		Term:         truncateRunes(strings.TrimSpace(r.Term), 120),
		Phonetic:     truncateRunes(strings.TrimSpace(r.Phonetic), 120),
		PartOfSpeech: truncateRunes(strings.TrimSpace(pos), 32),
		Meaning:      truncateRunes(strings.TrimSpace(r.Meaning), 500),
		Example:      truncateRunes(strings.TrimSpace(r.Example), 1000),
		Topic:        truncateRunes(strings.TrimSpace(r.Topic), 60),
		Tags:         NormalizeTags(r.Tags),
	}
}

func cellAt(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func isAllEmpty(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}
