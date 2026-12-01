package language_test

import (
	"archive/zip"
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/modules/language"
)

func buildTestXLSX(t *testing.T, shared []string, sheetXML string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	if len(shared) > 0 {
		sw, err := zw.Create("xl/sharedStrings.xml")
		require.NoError(t, err)
		_, _ = sw.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`))
		for _, s := range shared {
			_, _ = sw.Write([]byte(`<si><t>` + s + `</t></si>`))
		}
		_, _ = sw.Write([]byte(`</sst>`))
	}

	w, err := zw.Create("xl/worksheets/sheet1.xml")
	require.NoError(t, err)
	_, _ = w.Write([]byte(sheetXML))
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestParseLilinjiXLSXAndRejectLegacyXLS(t *testing.T) {
	shared := []string{
		"单词", "英音", "美音", "释义",
		"affair", "[əˈfeə(r)]", "[əˈfer]", "n. 事情；事务；私事",
		"abandon", "[əˈbændən]", "n. 放任；狂热\nvt. 遗弃；放弃",
	}
	sheet := `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <sheetData>
    <row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c></row>
    <row r="2"><c r="A2" t="s"><v>4</v></c><c r="B2" t="s"><v>5</v></c><c r="C2" t="s"><v>6</v></c><c r="D2" t="s"><v>7</v></c></row>
    <row r="3"><c r="A3" t="s"><v>8</v></c><c r="B3" t="s"><v>9</v></c><c r="C3" t="s"><v>9</v></c><c r="D3" t="s"><v>10</v></c></row>
    <row r="4"><c r="A4" t="inlineStr"><is><t>resilient</t></is></c><c r="D4" t="inlineStr"><is><t>adj. 有韧性的；能快速恢复的</t></is></c></row>
  </sheetData>
</worksheet>`

	data := buildTestXLSX(t, shared, sheet)
	parsed, err := language.ParseDatasetBytes("四级新大纲词汇表.xlsx", data, language.DatasetParseOptions{Limit: 100})
	require.NoError(t, err)
	require.Len(t, parsed.Items, 3)

	assert.Equal(t, "affair", parsed.Items[0].Term)
	assert.Equal(t, "美 [əˈfer] · 英 [əˈfeə(r)]", parsed.Items[0].Phonetic)
	assert.Equal(t, "n.", parsed.Items[0].PartOfSpeech)
	assert.Contains(t, parsed.Items[0].Meaning, "事情；事务")

	assert.Equal(t, "abandon", parsed.Items[1].Term)
	assert.Equal(t, "[əˈbændən]", parsed.Items[1].Phonetic)
	assert.Equal(t, "n./vt.", parsed.Items[1].PartOfSpeech)

	// Sparse row (no B4/C4) must still map D4 accurately to Meaning!
	assert.Equal(t, "resilient", parsed.Items[2].Term)
	assert.Equal(t, "", parsed.Items[2].Phonetic)
	assert.Equal(t, "adj.", parsed.Items[2].PartOfSpeech)
	assert.Contains(t, parsed.Items[2].Meaning, "有韧性的")

	// Legacy OLE2 .xls must return clear validation error
	ole2 := []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1, 0x00, 0x00}
	_, err = language.ParseDatasetBytes("Python词汇.xls", ole2, language.DatasetParseOptions{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), ".xls")
}

func TestParseLilinjiTXTWithBOM(t *testing.T) {
	raw := append([]byte{0xef, 0xbb, 0xbf}, []byte(
		"cart n.手推车, （两轮或四轮）运货马车\n"+
			"organize v.把…组织起来；使有条理，安排\n"+
			"take off phr.起飞；脱下；突然成功\n",
	)...)
	parsed, err := language.ParseDatasetBytes("四级真题核心词汇书.txt", raw, language.DatasetParseOptions{Limit: 50})
	require.NoError(t, err)
	require.Len(t, parsed.Items, 3)
	assert.Equal(t, "cart", parsed.Items[0].Term)
	assert.Equal(t, "n.", parsed.Items[0].PartOfSpeech)
	assert.Contains(t, parsed.Items[0].Meaning, "手推车")
	assert.Equal(t, "take off", parsed.Items[2].Term)
	assert.Equal(t, "phr.", parsed.Items[2].PartOfSpeech)
}

func TestParseOpenRussianNounsVerbsAdjectivesAndSlicing(t *testing.T) {
	nounsTSV := "bare\taccented\ttranslations_en\ttranslations_de\tgender\tpartner\tanimate\tindeclinable\tsg_only\tpl_only\tsg_nom\tsg_gen\tsg_dat\tsg_acc\tsg_inst\tsg_prep\tpl_nom\tpl_gen\tpl_dat\tpl_acc\tpl_inst\tpl_prep\n" +
		"человек\tчелове'к\tperson, people; man\tMensch\tm\t\t1\t0\t0\t0\tчелове'к\tчелове'ка\tчелове'ку\tчелове'ка\tчелове'ком\tчелове'ке\tлю'ди\tлюде'й\tлю'дям\tлюде'й\tлюдьми'\tлю'дях\n" +
		"пустой\tпусто'й\t\t\tm\t\t0\t0\t0\t0\t\t\t\t\t\t\t\t\t\t\t\t\n" +
		"книга\tкни'га\tbook, volume\tBuch\tf\t\t0\t0\t0\t0\tкни'га\tкни'ги\tкни'ге\tкни'гу\tкни'гой\tкни'ге\tкни'ги\tкни'г\tкни'гам\tкни'ги\tкни'гами\tкни'гах\n"

	parsedNouns, err := language.ParseDatasetBytes("nouns.csv", []byte(nounsTSV), language.DatasetParseOptions{Offset: 0, Limit: 10})
	require.NoError(t, err)
	require.Len(t, parsedNouns.Items, 2) // untranslated row skipped
	assert.Equal(t, 1, parsedNouns.SkippedCount)
	assert.Equal(t, "человек", parsedNouns.Items[0].Term)
	assert.Equal(t, "челове\u0301к", parsedNouns.Items[0].Phonetic)
	assert.Contains(t, parsedNouns.Items[0].PartOfSpeech, "сущ.")
	assert.Contains(t, parsedNouns.Items[0].PartOfSpeech, "одуш.")
	assert.Contains(t, parsedNouns.Items[0].Example, "челове\u0301ка")
	assert.Contains(t, parsedNouns.Items[0].Example, "лю\u0301ди")

	// Offset + Limit slicing on valid rows
	slicedNouns, err := language.ParseDatasetBytes("nouns.csv", []byte(nounsTSV), language.DatasetParseOptions{Offset: 1, Limit: 1})
	require.NoError(t, err)
	require.Len(t, slicedNouns.Items, 1)
	assert.Equal(t, "книга", slicedNouns.Items[0].Term)

	verbsTSV := "bare\taccented\ttranslations_en\ttranslations_de\taspect\tpartner\timperative_sg\timperative_pl\tpast_m\tpast_f\tpast_n\tpast_pl\tpresfut_sg1\tpresfut_sg2\tpresfut_sg3\tpresfut_pl1\tpresfut_pl2\tpresfut_pl3\n" +
		"сказать\tсказа'ть\tsay, tell, speak\tsagen\tperfective\tговорить\tскажи'\tскажи'те\tсказа'л\tсказа'ла\tсказа'ло\tсказа'ли\tскажу'\tска'жешь\tска'жет\tска'жем\tска'жете\tска'жут\n"
	parsedVerbs, err := language.ParseDatasetBytes("verbs.csv", []byte(verbsTSV), language.DatasetParseOptions{Limit: 10})
	require.NoError(t, err)
	require.Len(t, parsedVerbs.Items, 1)
	assert.Equal(t, "гл. (сов.)", parsedVerbs.Items[0].PartOfSpeech)
	assert.Contains(t, parsedVerbs.Items[0].Example, "говорить")
	assert.Contains(t, parsedVerbs.Items[0].Example, "скажу\u0301")
}

func TestNormalizeAllowedRemoteDatasetURL(t *testing.T) {
	rawURL, filename, err := language.NormalizeAllowedDatasetURL("https://github.com/lilinji/English/blob/main/3.四级/四级新大纲词汇表.xlsx")
	require.NoError(t, err)
	assert.Contains(t, rawURL, "https://raw.githubusercontent.com/lilinji/English/main/")
	assert.Equal(t, "四级新大纲词汇表.xlsx", filename)

	ruURL, ruFile, err := language.NormalizeAllowedDatasetURL("https://raw.githubusercontent.com/Badestrand/russian-dictionary/master/nouns.csv")
	require.NoError(t, err)
	assert.Equal(t, "https://raw.githubusercontent.com/Badestrand/russian-dictionary/master/nouns.csv", ruURL)
	assert.Equal(t, "nouns.csv", ruFile)

	// Reject untrusted hosts, HTTP, path traversal, and unsupported extensions
	for _, bad := range []string{
		"https://evil.example.com/lilinji/English/main/a.xlsx",
		"http://raw.githubusercontent.com/lilinji/English/main/a.xlsx",
		"https://github.com/otheruser/English/blob/main/a.xlsx",
		"https://raw.githubusercontent.com/lilinji/English/main/../secret.txt",
		"https://raw.githubusercontent.com/lilinji/English/main/assets/poster.png",
		"https://user:pass@raw.githubusercontent.com/lilinji/English/main/a.txt",
	} {
		_, _, err := language.NormalizeAllowedDatasetURL(bad)
		assert.Error(t, err, bad)
	}

	// Verify context cancellation / mock fetcher wiring
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = language.NewSafeDatasetFetcher(nil, 0).Fetch(ctx, ruURL, 1024)
	assert.Error(t, err)
}
