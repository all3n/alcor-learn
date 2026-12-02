package textbook

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

const (
	maxTreeJSONBytes      int64 = 16 << 20  // 16 MiB
	maxPartDownloadBytes  int64 = 150 << 20 // 150 MiB per chunk
	maxMergedPDFBytes     int64 = 350 << 20 // 350 MiB combined PDF
	chinaTextbookTreeAPI        = "https://api.github.com/repos/TapXWorld/ChinaTextbook/git/trees/master?recursive=1"
	chinaTextbookRawBase        = "https://raw.githubusercontent.com/TapXWorld/ChinaTextbook/master"
)

// TextbookFetcher abstracts remote HTTPS downloads from TapXWorld/ChinaTextbook for testability.
type TextbookFetcher interface {
	FetchTree(ctx context.Context) ([]byte, error)
	DownloadFile(ctx context.Context, repoRelPath string, dst io.Writer, maxBytes int64) (int64, error)
}

// IPResolver resolves hostnames to IPs for public-IP SSRF checks.
type IPResolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

// SafeTextbookFetcher performs allowlisted HTTPS:443 downloads from GitHub with public-IP DNS verification.
type SafeTextbookFetcher struct {
	treeClient *http.Client
	fileClient *http.Client
}

// NewSafeTextbookFetcher creates a safe HTTPS fetcher for TapXWorld/ChinaTextbook.
func NewSafeTextbookFetcher(resolver IPResolver) *SafeTextbookFetcher {
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	dialer := &net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
		ResponseHeaderTimeout: 20 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			ips, err := resolvePublicIPs(ctx, resolver, host)
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, ip := range ips {
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
	redirectCheck := func(req *http.Request, via []*http.Request) error {
		if len(via) >= 4 {
			return fmt.Errorf("too many redirects")
		}
		if req.URL.Scheme != "https" || (req.URL.Port() != "" && req.URL.Port() != "443") {
			return fmt.Errorf("redirect must stay on HTTPS:443")
		}
		return nil
	}
	return &SafeTextbookFetcher{
		treeClient: &http.Client{Transport: transport, Timeout: 35 * time.Second, CheckRedirect: redirectCheck},
		fileClient: &http.Client{Transport: transport, Timeout: 240 * time.Second, CheckRedirect: redirectCheck},
	}
}

// FetchTree fetches the recursive Git tree metadata JSON of TapXWorld/ChinaTextbook (~150 KB compressed).
func (f *SafeTextbookFetcher) FetchTree(ctx context.Context) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, chinaTextbookTreeAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Alcor-Learn/0.1 (+chinatextbook-indexer)")
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := f.treeClient.Do(req)
	if err != nil {
		return nil, errs.ErrBadRequest.WithMessage("同步 ChinaTextbook 目录索引失败，请检查网络连接或执行 make vendor-datasets")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errs.ErrBadRequest.WithMessage(fmt.Sprintf("GitHub 目录接口返回状态 %d，请稍后重试或执行 make vendor-datasets", resp.StatusCode))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxTreeJSONBytes+1))
	if err != nil {
		return nil, errs.ErrBadRequest.WithMessage("读取 ChinaTextbook 目录索引响应失败")
	}
	if int64(len(data)) > maxTreeJSONBytes {
		return nil, errs.ErrValidation.WithMessage("目录索引响应超出大小限制")
	}
	return data, nil
}

// DownloadFile streams one allowlisted .pdf or .pdf.<N> blob from raw.githubusercontent.com/TapXWorld/ChinaTextbook/master.
func (f *SafeTextbookFetcher) DownloadFile(ctx context.Context, repoRelPath string, dst io.Writer, maxBytes int64) (int64, error) {
	rawURL, err := BuildAllowedRawBlobURL(repoRelPath)
	if err != nil {
		return 0, err
	}
	if maxBytes <= 0 {
		maxBytes = maxPartDownloadBytes
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "Alcor-Learn/0.1 (+chinatextbook-downloader)")

	resp, err := f.fileClient.Do(req)
	if err != nil {
		return 0, errs.ErrBadRequest.WithMessage("下载远程教材 PDF 失败，请检查网络连接后重试")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, errs.ErrBadRequest.WithMessage(fmt.Sprintf("远程教材仓库返回状态 %d", resp.StatusCode))
	}

	written, err := io.Copy(dst, io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return written, errs.ErrBadRequest.WithMessage("流式接收教材文件失败")
	}
	if written > maxBytes {
		return written, errs.ErrValidation.WithMessage("单个教材分片超过 150 MiB 安全限制")
	}
	return written, nil
}

// BuildAllowedRawBlobURL validates a TapXWorld/ChinaTextbook repo-relative blob path and returns a canonical escaped HTTPS URL.
func BuildAllowedRawBlobURL(repoRelPath string) (string, error) {
	clean, err := ValidateAllowedRepoBlobPath(repoRelPath)
	if err != nil {
		return "", err
	}
	segs := strings.Split(clean, "/")
	escaped := make([]string, 0, len(segs))
	for _, seg := range segs {
		escaped = append(escaped, url.PathEscape(seg))
	}
	return chinaTextbookRawBase + "/" + strings.Join(escaped, "/"), nil
}

func resolvePublicIPs(ctx context.Context, resolver IPResolver, host string) ([]net.IP, error) {
	trimmed := strings.TrimSpace(host)
	if trimmed == "" || strings.EqualFold(trimmed, "localhost") {
		return nil, errors.New("disallowed internal host")
	}
	if ip := net.ParseIP(trimmed); ip != nil {
		if !isPublicIP(ip) {
			return nil, errors.New("disallowed private IP")
		}
		return []net.IP{ip}, nil
	}
	addrs, err := resolver.LookupIPAddr(ctx, trimmed)
	if err != nil || len(addrs) == 0 {
		return nil, errors.New("dns resolution failed")
	}
	out := make([]net.IP, 0, len(addrs))
	for _, addr := range addrs {
		if !isPublicIP(addr.IP) {
			return nil, errors.New("resolved private or non-public IP")
		}
		out = append(out, addr.IP)
	}
	return out, nil
}

func isPublicIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return !ip.IsLoopback() && !ip.IsPrivate() && !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast() && !ip.IsUnspecified() && !ip.IsMulticast()
}

// DownloadAndMergePDF downloads all parts in order into a temp file under vendorDir, validates the %PDF- header,
// and atomically renames the merged PDF to its final local cache path.
func DownloadAndMergePDF(ctx context.Context, fetcher TextbookFetcher, vendorDir, logicalSourcePath string, partPaths []string) (string, int64, error) {
	if fetcher == nil {
		return "", 0, errs.ErrInternal.WithMessage("未初始化教材下载器")
	}
	logical, err := ValidateLogicalPDFPath(logicalSourcePath)
	if err != nil {
		return "", 0, err
	}
	if len(partPaths) == 0 {
		partPaths = []string{logical}
	}
	for _, p := range partPaths {
		if _, err := ValidateAllowedRepoBlobPath(p); err != nil {
			return "", 0, err
		}
	}

	relPath := CachedPDFRelPath(logical)
	targetAbs, err := ResolveVendorFilePath(vendorDir, relPath, true)
	if err != nil {
		return "", 0, err
	}
	tmpAbs := targetAbs + fmt.Sprintf(".tmp-%d", time.Now().UnixNano())
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpAbs)
		}
	}()

	outFile, err := os.OpenFile(tmpAbs, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return "", 0, err
	}

	var totalBytes int64
	for _, part := range partPaths {
		remaining := maxMergedPDFBytes - totalBytes
		if remaining <= 0 {
			_ = outFile.Close()
			return "", 0, errs.ErrValidation.WithMessage("教材总体积超出 350 MiB 安全上限")
		}
		partCap := maxPartDownloadBytes
		if remaining < partCap {
			partCap = remaining
		}
		n, err := fetcher.DownloadFile(ctx, part, outFile, partCap)
		if err != nil {
			_ = outFile.Close()
			return "", 0, err
		}
		totalBytes += n
	}

	if err := outFile.Sync(); err != nil {
		_ = outFile.Close()
		return "", 0, err
	}
	if err := outFile.Close(); err != nil {
		return "", 0, err
	}

	if totalBytes < 5 || !hasPDFMagic(tmpAbs) {
		return "", 0, errs.ErrValidation.WithMessage("下载的文件不是有效的 PDF 格式（缺少 PDF 魔数头）")
	}
	if err := os.Rename(tmpAbs, targetAbs); err != nil {
		return "", 0, err
	}
	cleanupTmp = false
	return relPath, totalBytes, nil
}
