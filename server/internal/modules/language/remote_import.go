package language

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

// ErrDisallowedRemoteSource rejects URLs outside the two allowlisted open-source GitHub repositories.
var ErrDisallowedRemoteSource = errs.ErrValidation.WithMessage("在线词库导入仅允许公开白名单仓库：github.com/lilinji/English 与 github.com/Badestrand/russian-dictionary")

// DatasetFetcher downloads bytes from a validated remote dataset URL.
type DatasetFetcher interface {
	Fetch(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error)
}

// IPResolver resolves DNS hostnames to IP addresses for SSRF validation.
type IPResolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

// SafeDatasetFetcher fetches HTTPS resources while enforcing public IP resolution and byte limits.
type SafeDatasetFetcher struct {
	client *http.Client
}

// NewSafeDatasetFetcher constructs a public-IP-restricted HTTPS fetcher for dataset files.
func NewSafeDatasetFetcher(resolver IPResolver, timeout time.Duration) *SafeDatasetFetcher {
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	if timeout <= 0 {
		timeout = 25 * time.Second
	}
	dialer := &net.Dialer{Timeout: 6 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
		ResponseHeaderTimeout: 12 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			ips, err := resolvePublicDatasetIPs(ctx, resolver, host)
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
	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 4 {
				return fmt.Errorf("too many redirects")
			}
			if req.URL.Scheme != "https" || (req.URL.Port() != "" && req.URL.Port() != "443") {
				return fmt.Errorf("redirect must stay on HTTPS:443")
			}
			return nil
		},
	}
	return &SafeDatasetFetcher{client: client}
}

// Fetch downloads up to maxBytes from an already allowlisted raw GitHub URL.
func (f *SafeDatasetFetcher) Fetch(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error) {
	normalized, _, err := NormalizeAllowedDatasetURL(rawURL)
	if err != nil {
		return nil, err
	}
	if maxBytes <= 0 {
		maxBytes = maxUploadFileBytes
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, normalized, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Alcor-Learn/0.1 (+language-dataset-importer)")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, errs.ErrBadRequest.WithMessage("拉取远程开源词表失败，请检查网络连接或改用本地文件上传")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errs.ErrBadRequest.WithMessage(fmt.Sprintf("远程词库返回状态 %d，请确认仓库文件路径有效", resp.StatusCode))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, errs.ErrBadRequest.WithMessage("读取远程词表内容失败")
	}
	if int64(len(data)) > maxBytes {
		return nil, errs.ErrValidation.WithMessage("远程词表文件超过 15 MiB 限制，请下载到本地筛选后上传")
	}
	return data, nil
}

// NormalizeAllowedDatasetURL validates that rawInput points strictly to an allowed file inside
// github.com/lilinji/English or github.com/Badestrand/russian-dictionary and returns the canonical
// raw.githubusercontent.com HTTPS URL plus base filename.
func NormalizeAllowedDatasetURL(rawInput string) (string, string, error) {
	canonical, _, _, filename, err := ParseAllowedDatasetURL(rawInput)
	return canonical, filename, err
}

// ParseAllowedDatasetURL validates rawInput against the two allowlisted repositories and returns
// canonicalURL, repoKey ("lilinji/English" | "Badestrand/russian-dictionary"), repoRelPath, and filename.
func ParseAllowedDatasetURL(rawInput string) (string, string, string, string, error) {
	rawInput = strings.TrimSpace(rawInput)
	if rawInput == "" {
		return "", "", "", "", ErrDisallowedRemoteSource
	}
	u, err := url.Parse(rawInput)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" {
		return "", "", "", "", ErrDisallowedRemoteSource
	}
	if u.Port() != "" && u.Port() != "443" {
		return "", "", "", "", ErrDisallowedRemoteSource
	}

	// Reject raw "../" traversal before path cleaning
	unescapedPath, err := url.PathUnescape(u.Path)
	if err != nil {
		return "", "", "", "", ErrDisallowedRemoteSource
	}
	for _, seg := range strings.Split(unescapedPath, "/") {
		if seg == ".." || seg == "." {
			return "", "", "", "", ErrDisallowedRemoteSource
		}
	}

	host := strings.ToLower(u.Hostname())
	segs := splitNonEmptySegments(unescapedPath)

	var owner, repo, ref string
	var fileSegs []string

	switch host {
	case "github.com":
		// Expected: /<owner>/<repo>/blob/<ref>/<file...> or /<owner>/<repo>/raw/<ref>/<file...>
		if len(segs) < 5 || (segs[2] != "blob" && segs[2] != "raw") {
			return "", "", "", "", ErrDisallowedRemoteSource
		}
		owner, repo, ref = segs[0], segs[1], segs[3]
		fileSegs = segs[4:]
	case "raw.githubusercontent.com":
		// Expected: /<owner>/<repo>/<ref>/<file...>
		if len(segs) < 4 {
			return "", "", "", "", ErrDisallowedRemoteSource
		}
		owner, repo, ref = segs[0], segs[1], segs[2]
		fileSegs = segs[3:]
	default:
		return "", "", "", "", ErrDisallowedRemoteSource
	}

	filename := fileSegs[len(fileSegs)-1]
	ext := strings.ToLower(path.Ext(filename))

	switch {
	case strings.EqualFold(owner, "lilinji") && strings.EqualFold(repo, "English"):
		owner, repo = "lilinji", "English"
		if ext != ".xlsx" && ext != ".txt" && ext != ".csv" && ext != ".tsv" {
			return "", "", "", "", errs.ErrValidation.WithMessage("lilinji/English 仅支持导入 .xlsx、.txt、.csv 或 .tsv 词书文件")
		}
	case strings.EqualFold(owner, "Badestrand") && strings.EqualFold(repo, "russian-dictionary"):
		owner, repo = "Badestrand", "russian-dictionary"
		if ext != ".csv" && ext != ".tsv" && ext != ".txt" {
			return "", "", "", "", errs.ErrValidation.WithMessage("Badestrand/russian-dictionary 仅支持导入 .csv、.tsv 或 .txt 词典文件")
		}
	default:
		return "", "", "", "", ErrDisallowedRemoteSource
	}

	if ref == "" {
		return "", "", "", "", ErrDisallowedRemoteSource
	}
	encodedSegs := make([]string, 0, 3+len(fileSegs))
	encodedSegs = append(encodedSegs, url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(ref))
	for _, s := range fileSegs {
		encodedSegs = append(encodedSegs, url.PathEscape(s))
	}
	canonical := "https://raw.githubusercontent.com/" + strings.Join(encodedSegs, "/")
	repoKey := owner + "/" + repo
	repoRelPath := strings.Join(fileSegs, "/")
	return canonical, repoKey, repoRelPath, filename, nil
}

func splitNonEmptySegments(p string) []string {
	raw := strings.Split(p, "/")
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func resolvePublicDatasetIPs(ctx context.Context, resolver IPResolver, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicDatasetIP(ip) {
			return nil, fmt.Errorf("private IP not allowed")
		}
		return []net.IP{ip}, nil
	}
	addrs, err := resolver.LookupIPAddr(ctx, host)
	if err != nil || len(addrs) == 0 {
		return nil, fmt.Errorf("dns lookup failed")
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		if !isPublicDatasetIP(a.IP) {
			return nil, fmt.Errorf("resolved to non-public IP %s", a.IP)
		}
		ips = append(ips, a.IP)
	}
	return ips, nil
}

func isPublicDatasetIP(ip net.IP) bool {
	return ip != nil && !ip.IsLoopback() && !ip.IsPrivate() &&
		!ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast() &&
		!ip.IsUnspecified() && !ip.IsMulticast()
}
