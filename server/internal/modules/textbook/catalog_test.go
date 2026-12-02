package textbook_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/modules/textbook"
)

func TestParseGitHubTreeNormalizesSplitsAndFiltersNoise(t *testing.T) {
	payload := `{
		"truncated": false,
		"tree": [
			{"path": ".cache/index", "type": "blob", "size": 100},
			{"path": "README.md", "type": "blob", "size": 200},
			{"path": "merge.exe", "type": "blob", "size": 5000},
			{"path": "小学/数学/人教版/义务教育教科书 · 数学一年级上册.pdf", "type": "blob", "size": 12000000},
			{"path": "初中/体育与健康/华中师大版-华中师范大学出版社/七年级/义务教育教科书·体育与健康七年级全一册.pdf_merge_folder/义务教育教科书·体育与健康七年级全一册.pdf.10", "type": "blob", "size": 5000000},
			{"path": "初中/体育与健康/华中师大版-华中师范大学出版社/七年级/义务教育教科书·体育与健康七年级全一册.pdf_merge_folder/义务教育教科书·体育与健康七年级全一册.pdf.2", "type": "blob", "size": 35000000},
			{"path": "初中/体育与健康/华中师大版-华中师范大学出版社/七年级/义务教育教科书·体育与健康七年级全一册.pdf_merge_folder/义务教育教科书·体育与健康七年级全一册.pdf.1", "type": "blob", "size": 35000000},
			{"path": "大学/高等数学/同济大学高等数学第七版/同济高等数学第七版上册.pdf", "type": "blob", "size": 42000000},
			{"path": "学数学最重要的刷习题在这里/必刷题.pdf", "type": "blob", "size": 8000000}
		]
	}`

	books, err := textbook.ParseGitHubTree([]byte(payload))
	require.NoError(t, err)
	require.Len(t, books, 4)

	assert.Equal(t, "小学", books[0].Stage)
	assert.Equal(t, "数学", books[0].Subject)
	assert.Equal(t, "人教版", books[0].Edition)
	assert.Equal(t, "一年级上册", books[0].Grade)
	assert.Equal(t, 1, books[0].PartCount)

	assert.Equal(t, "初中", books[1].Stage)
	assert.Equal(t, "体育与健康", books[1].Subject)
	assert.Equal(t, "华中师大版-华中师范大学出版社", books[1].Edition)
	assert.Equal(t, "七年级", books[1].Grade)
	assert.Equal(t, "初中/体育与健康/华中师大版-华中师范大学出版社/七年级/义务教育教科书·体育与健康七年级全一册.pdf", books[1].SourcePath)
	assert.Equal(t, 3, books[1].PartCount)
	assert.Equal(t, int64(75000000), books[1].SizeBytes)
	assert.Equal(t, []string{
		"初中/体育与健康/华中师大版-华中师范大学出版社/七年级/义务教育教科书·体育与健康七年级全一册.pdf_merge_folder/义务教育教科书·体育与健康七年级全一册.pdf.1",
		"初中/体育与健康/华中师大版-华中师范大学出版社/七年级/义务教育教科书·体育与健康七年级全一册.pdf_merge_folder/义务教育教科书·体育与健康七年级全一册.pdf.2",
		"初中/体育与健康/华中师大版-华中师范大学出版社/七年级/义务教育教科书·体育与健康七年级全一册.pdf_merge_folder/义务教育教科书·体育与健康七年级全一册.pdf.10",
	}, books[1].PartPaths)

	assert.Equal(t, "大学", books[2].Stage)
	assert.Equal(t, "高等数学", books[2].Subject)
	assert.Equal(t, "习题与教辅", books[3].Stage)
	assert.Equal(t, "数学", books[3].Subject)
}

func TestParseGitLsTreeSupportsOctalQuotedPaths(t *testing.T) {
	raw := "100644 blob abc1234    2048\t\"\\351\\253\\230\\344\\270\\255/\\346\\225\\260\\345\\255\\246/人教版A版/必修第一册.pdf\"\n" +
		"100644 blob abc9999\t\"大学/线性代数/线性代数第五版.pdf\"\n" +
		"100644 blob def5678     512\tREADME.md\n"
	books, err := textbook.ParseGitLsTree([]byte(raw))
	require.NoError(t, err)
	require.Len(t, books, 2)
	assert.Equal(t, "高中", books[0].Stage)
	assert.Equal(t, "数学", books[0].Subject)
	assert.Equal(t, "必修第一册", books[0].Title)
	assert.Equal(t, int64(2048), books[0].SizeBytes)
	assert.Equal(t, "大学", books[1].Stage)
	assert.Equal(t, "线性代数", books[1].Subject)
	assert.Equal(t, int64(0), books[1].SizeBytes)
}

func TestResolveVendorFilePathRejectsTraversalAndSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outsideDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outsideDir, "secret.pdf"), []byte("%PDF-1.4\nsecret"), 0o644))

	linkPath := filepath.Join(root, "TapXWorld")
	require.NoError(t, os.Symlink(outsideDir, linkPath))

	_, err := textbook.ResolveVendorFilePath(root, "../escape.pdf", false)
	require.Error(t, err)

	_, err = textbook.ResolveVendorFilePath(root, "TapXWorld/ChinaTextbook/pdfs/secret.pdf", false)
	require.Error(t, err)

	_, _, ok := textbook.ResolveExistingVendorFile(root, "TapXWorld/secret.pdf")
	assert.False(t, ok)

	_, err = textbook.ValidateAllowedRepoBlobPath("merge.exe")
	require.Error(t, err)
	_, err = textbook.ValidateAllowedRepoBlobPath("小学/数学/test.pdf.1")
	require.NoError(t, err)
}
