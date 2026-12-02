package textbook

import (
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubResolver map[string][]net.IPAddr

func (s stubResolver) LookupIPAddr(_ context.Context, host string) ([]net.IPAddr, error) {
	return s[host], nil
}

type stubPartFetcher struct {
	parts map[string][]byte
}

func (f stubPartFetcher) FetchTree(context.Context) ([]byte, error) {
	return nil, nil
}

func (f stubPartFetcher) DownloadFile(_ context.Context, relPath string, dst io.Writer, _ int64) (int64, error) {
	data, ok := f.parts[relPath]
	if !ok {
		return 0, os.ErrNotExist
	}
	n, err := dst.Write(data)
	return int64(n), err
}

func TestResolvePublicIPsBlocksPrivateAddresses(t *testing.T) {
	res := stubResolver{
		"internal.test": {{IP: net.ParseIP("127.0.0.1")}},
		"lan.test":      {{IP: net.ParseIP("10.0.0.5")}},
		"public.test":   {{IP: net.ParseIP("140.82.112.4")}},
	}
	_, err := resolvePublicIPs(context.Background(), res, "internal.test")
	require.Error(t, err)
	_, err = resolvePublicIPs(context.Background(), res, "lan.test")
	require.Error(t, err)
	ips, err := resolvePublicIPs(context.Background(), res, "public.test")
	require.NoError(t, err)
	require.Len(t, ips, 1)
}

func TestBuildAllowedRawBlobURLEscapesUnicodeAndRejectsInvalid(t *testing.T) {
	u, err := BuildAllowedRawBlobURL("小学/数学/人教版/一年级上册.pdf")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(u, chinaTextbookRawBase+"/"))
	assert.Contains(t, u, "%E5%B0%8F%E5%AD%A6")

	_, err = BuildAllowedRawBlobURL("../../etc/passwd")
	require.Error(t, err)
	_, err = BuildAllowedRawBlobURL("README.md")
	require.Error(t, err)
}

func TestDownloadAndMergePDFConcatenatesSplitPartsAndValidatesHeader(t *testing.T) {
	vendorDir := t.TempDir()
	logical := "初中/体育/test.pdf"
	part1 := "初中/体育/test.pdf_merge_folder/test.pdf.1"
	part2 := "初中/体育/test.pdf_merge_folder/test.pdf.2"

	fetcher := stubPartFetcher{
		parts: map[string][]byte{
			part1: []byte("%PDF-1.7\nchunk1-"),
			part2: []byte("chunk2-EOF"),
		},
	}
	rel, sz, err := DownloadAndMergePDF(context.Background(), fetcher, vendorDir, logical, []string{part1, part2})
	require.NoError(t, err)
	assert.Equal(t, CachedPDFRelPath(logical), rel)
	assert.Equal(t, int64(len("%PDF-1.7\nchunk1-chunk2-EOF")), sz)

	abs, diskSize, ok := ResolveExistingVendorFile(vendorDir, rel)
	require.True(t, ok)
	assert.Equal(t, sz, diskSize)
	got, err := os.ReadFile(abs)
	require.NoError(t, err)
	assert.Equal(t, "%PDF-1.7\nchunk1-chunk2-EOF", string(got))

	// Reject non-PDF magic bytes and leave no temp files behind
	badFetcher := stubPartFetcher{
		parts: map[string][]byte{"小学/语文/bad.pdf": []byte("<html>not a pdf</html>")},
	}
	_, _, err = DownloadAndMergePDF(context.Background(), badFetcher, vendorDir, "小学/语文/bad.pdf", nil)
	require.Error(t, err)
	badDir := filepath.Join(vendorDir, "TapXWorld/ChinaTextbook/pdfs/小学/语文")
	entries, _ := os.ReadDir(badDir)
	assert.Empty(t, entries)
}
