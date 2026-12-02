package english1000h_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/modules/english1000h"
)

func TestVendorStoreOrderingAndContainmentSecurity(t *testing.T) {
	vendorDir := t.TempDir()
	repoDir := filepath.Join(vendorDir, filepath.FromSlash(english1000h.VendorRepo))

	files := map[string]string{
		"1000-hours/intro.md":                                   "# 简要说明\nintro",
		"1000-hours/sounds-of-american-english/3.1.10-x.md":     "# 3.1.10. x\nx",
		"1000-hours/sounds-of-american-english/3.1.2-ɑ.md":      "# 3.1.2. ɑ\nɑ",
		"1000-hours/sounds-of-american-english/0-intro.md":      "# 语音塑造\n0",
		"1000-hours/public/images/mouth.svg":                    "<svg></svg>",
		"1000-hours/public/audios/a.mp3":                        "ID3dummy",
		"book/chapter1.md":                                      "# 第一章 起点\nch1",
		"enjoy/src/secret.md":                                   "# enjoy source should be ignored",
	}
	for rel, body := range files {
		full := filepath.Join(repoDir, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(body), 0o644))
	}

	// Symlink pointing outside vendorDir must be blocked.
	outside := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outside, "leak.mp3"), []byte("secret"), 0o644))
	require.NoError(t, os.Symlink(filepath.Join(outside, "leak.mp3"), filepath.Join(repoDir, "1000-hours/public/audios/leak.mp3")))

	store := english1000h.NewVendorStore(vendorDir)
	assert.True(t, store.Installed())

	catalog := store.ListCatalog()
	require.Len(t, catalog, 5)
	assert.Equal(t, "1000-hours/intro.md", catalog[0].Path)
	assert.Equal(t, "1000-hours/sounds-of-american-english/0-intro.md", catalog[1].Path)
	assert.Equal(t, "1000-hours/sounds-of-american-english/3.1.2-ɑ.md", catalog[2].Path)
	assert.Equal(t, "1000-hours/sounds-of-american-english/3.1.10-x.md", catalog[3].Path)
	assert.Equal(t, "book/chapter1.md", catalog[4].Path)

	_, _, _, _, err := store.ReadLesson("enjoy/src/secret.md")
	require.Error(t, err)
	_, _, _, _, err = store.ReadLesson("../etc/passwd")
	require.Error(t, err)

	absAudio, mime, err := store.ResolveAsset("1000-hours/public/audios/a.mp3")
	require.NoError(t, err)
	assert.Equal(t, "audio/mpeg", mime)
	assert.FileExists(t, absAudio)

	_, _, err = store.ResolveAsset("1000-hours/public/audios/leak.mp3")
	require.Error(t, err)
	_, _, err = store.ResolveAsset("1000-hours/intro.md")
	require.Error(t, err)
}
