package language_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/language"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

type failingDatasetFetcher struct{}

func (failingDatasetFetcher) Fetch(_ context.Context, rawURL string, _ int64) ([]byte, error) {
	return nil, errors.New("network disabled in test for " + rawURL)
}

func buildVendorTestXLSX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	sw, err := zw.Create("xl/sharedStrings.xml")
	require.NoError(t, err)
	_, _ = sw.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<si><t>单词</t></si><si><t>英音</t></si><si><t>美音</t></si><si><t>释义</t></si>` +
		`<si><t>resilient</t></si><si><t>[rɪˈzɪliənt]</t></si><si><t>adj. 有韧性的；适应力强的</t></si>` +
		`</sst>`))
	w, err := zw.Create("xl/worksheets/sheet1.xml")
	require.NoError(t, err)
	_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
		`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c></row>` +
		`<row r="2"><c r="A2" t="s"><v>4</v></c><c r="B2" t="s"><v>5</v></c><c r="C2" t="s"><v>5</v></c><c r="D2" t="s"><v>6</v></c></row>` +
		`</sheetData></worksheet>`))
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestVendorStoreScanningAndSecurityBoundaries(t *testing.T) {
	vendorRoot := t.TempDir()
	enRoot := filepath.Join(vendorRoot, "lilinji", "English")
	ruRoot := filepath.Join(vendorRoot, "Badestrand", "russian-dictionary")

	require.NoError(t, os.MkdirAll(filepath.Join(enRoot, ".git", "objects"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(enRoot, "assets"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(enRoot, "3.四级"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(enRoot, "9.扇贝英语（IT）"), 0o755))
	require.NoError(t, os.MkdirAll(ruRoot, 0o755))

	// Valid importable files
	xlsxBytes := buildVendorTestXLSX(t)
	require.NoError(t, os.WriteFile(filepath.Join(enRoot, "3.四级", "四级新大纲词汇表.xlsx"), xlsxBytes, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(enRoot, "9.扇贝英语（IT）", "四级真题核心词汇书.txt"), []byte("cart n.手推车\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(ruRoot, "nouns.csv"), []byte("bare\taccented\ttranslations_en\ttranslations_de\tgender\nчеловек\tчелове'к\tperson\tMensch\tm\n"), 0o644))

	// Ignored non-importable files (.pdf, .xls, .png, .git internals)
	require.NoError(t, os.WriteFile(filepath.Join(enRoot, "3.四级", "讲义.pdf"), []byte("%PDF-1.4"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(enRoot, "9.扇贝英语（IT）", "legacy.xls"), []byte("xls"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(enRoot, "assets", "poster.png"), []byte("png"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(enRoot, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644))

	// Outside secret file + symlink escape attempt
	outsideFile := filepath.Join(t.TempDir(), "secret.txt")
	require.NoError(t, os.WriteFile(outsideFile, []byte("secret n.秘密\n"), 0o644))
	_ = os.Symlink(outsideFile, filepath.Join(enRoot, "3.四级", "escape.txt"))

	store := language.NewVendorStore(vendorRoot)

	enCatalogs := store.ListCatalogs("en")
	require.Len(t, enCatalogs, 1)
	assert.True(t, enCatalogs[0].Installed)
	assert.Equal(t, 2, enCatalogs[0].FileCount)
	assert.Equal(t, "3.四级", enCatalogs[0].Files[0].Group)
	assert.Equal(t, "3.四级/四级新大纲词汇表.xlsx", enCatalogs[0].Files[0].RelativePath)
	assert.Equal(t, "9.扇贝英语（IT）/四级真题核心词汇书.txt", enCatalogs[0].Files[1].RelativePath)

	ruCatalogs := store.ListCatalogs("ru")
	require.Len(t, ruCatalogs, 1)
	assert.True(t, ruCatalogs[0].Installed)
	assert.Equal(t, 1, ruCatalogs[0].FileCount)
	assert.Equal(t, "根目录", ruCatalogs[0].Files[0].Group)

	// Valid reads succeed
	data, fname, err := store.ReadVendorFile("lilinji/English", "3.四级/四级新大纲词汇表.xlsx")
	require.NoError(t, err)
	assert.Equal(t, "四级新大纲词汇表.xlsx", fname)
	assert.Equal(t, xlsxBytes, data)

	// Reject disallowed repo, traversal, disallowed extension, and symlink outside repo root
	_, _, err = store.ReadVendorFile("other/repo", "a.txt")
	assert.ErrorIs(t, err, errs.ErrValidation)

	_, _, err = store.ReadVendorFile("lilinji/English", "../russian-dictionary/nouns.csv")
	assert.ErrorIs(t, err, errs.ErrValidation)

	_, _, err = store.ReadVendorFile("lilinji/English", "3.四级/讲义.pdf")
	assert.ErrorIs(t, err, errs.ErrValidation)

	_, _, err = store.ReadVendorFile("lilinji/English", "3.四级/escape.txt")
	assert.ErrorIs(t, err, errs.ErrValidation)

	_, _, err = store.ReadVendorFile("lilinji/English", "3.四级/missing.xlsx")
	assert.ErrorIs(t, err, errs.ErrNotFound)
}

func TestImportVocabRemotePrefersLocalVendorZeroNetwork(t *testing.T) {
	vendorRoot := t.TempDir()
	enDir := filepath.Join(vendorRoot, "lilinji", "English", "3.四级")
	require.NoError(t, os.MkdirAll(enDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(enDir, "四级新大纲词汇表.xlsx"), buildVendorTestXLSX(t), 0o644))

	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())

	svc := language.NewService(
		language.NewRepository(db),
		database.NewTransactor(db),
		language.WithVendorDir(vendorRoot),
		language.WithDatasetFetcher(failingDatasetFetcher{}),
	)

	// Even with failingDatasetFetcher, importing the matching GitHub URL succeeds from local data/vendor!
	res, err := svc.ImportVocabRemote(context.Background(), 1, language.ImportRemoteInput{
		LanguageCode: "en",
		SourceURL:    "https://github.com/lilinji/English/blob/main/3.四级/四级新大纲词汇表.xlsx",
		DefaultTags:  []string{"四级"},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, res.CreatedCount)
	require.NotNil(t, res.Book)
	assert.Equal(t, language.BookSourceVendor, res.Book.SourceType)

	// Direct ImportVocabVendor also works
	res2, err := svc.ImportVocabVendor(context.Background(), 1, language.ImportVendorInput{
		LanguageCode: "en",
		Repo:         "lilinji/English",
		RelativePath: "3.四级/四级新大纲词汇表.xlsx",
		BookName:     "本地Vendor四级",
	})
	require.NoError(t, err)
	assert.Equal(t, 1, res2.MergedCount)
	require.NotNil(t, res2.Book)
	assert.Equal(t, language.BookSourceVendor, res2.Book.SourceType)
}
