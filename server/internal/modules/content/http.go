package content

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Resolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

type Fetcher interface {
	Get(context.Context, string, int64, ...string) ([]byte, string, error)
}

type SafeFetcher struct{ client *http.Client }

func NewSafeFetcher(resolver Resolver, timeout time.Duration) *SafeFetcher {
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
		ResponseHeaderTimeout: 10 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			ips, err := resolvePublic(ctx, resolver, host)
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, ip := range ips {
				connection, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return connection, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
	fetcher := &SafeFetcher{}
	fetcher.client = &http.Client{Transport: transport, Timeout: timeout, CheckRedirect: func(request *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("too many redirects")
		}
		return validateHTTPSURL(request.URL)
	}}
	return fetcher
}

func (f *SafeFetcher) Get(ctx context.Context, rawURL string, maxBytes int64, contentTypes ...string) ([]byte, string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || validateHTTPSURL(parsed) != nil {
		return nil, "", fmt.Errorf("only public HTTPS URLs are allowed")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("User-Agent", "Alcor-Learn/0.1 (+content-source)")
	request.Header.Set("Accept", strings.Join(contentTypes, ", "))
	response, err := f.client.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, "", fmt.Errorf("source returned %s", response.Status)
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(response.Header.Get("Content-Type"), ";")[0]))
	if len(contentTypes) > 0 {
		allowed := false
		for _, candidate := range contentTypes {
			if strings.EqualFold(contentType, candidate) {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, contentType, fmt.Errorf("unsupported content type %q", contentType)
		}
	}
	if maxBytes <= 0 {
		maxBytes = 4 << 20
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, contentType, err
	}
	if int64(len(data)) > maxBytes {
		return nil, contentType, fmt.Errorf("source response exceeds %d bytes", maxBytes)
	}
	return data, contentType, nil
}

func validateHTTPSURL(value *url.URL) error {
	if value == nil || value.Scheme != "https" || value.Hostname() == "" || value.User != nil {
		return fmt.Errorf("invalid HTTPS URL")
	}
	if port := value.Port(); port != "" && port != "443" {
		return fmt.Errorf("only HTTPS port 443 is allowed")
	}
	if ip := net.ParseIP(value.Hostname()); ip != nil && !isPublicIP(ip) {
		return fmt.Errorf("private IP is not allowed")
	}
	return nil
}

func resolvePublic(ctx context.Context, resolver Resolver, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicIP(ip) {
			return nil, fmt.Errorf("private IP is not allowed")
		}
		return []net.IP{ip}, nil
	}
	addresses, err := resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("host has no addresses")
	}
	ips := make([]net.IP, 0, len(addresses))
	for _, address := range addresses {
		if !isPublicIP(address.IP) {
			return nil, fmt.Errorf("host resolved to private IP %s", address.IP)
		}
		ips = append(ips, address.IP)
	}
	return ips, nil
}

func isPublicIP(ip net.IP) bool {
	return ip != nil && !ip.IsLoopback() && !ip.IsPrivate() && !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast() && !ip.IsUnspecified() && !ip.IsMulticast()
}

func portOrDefault(value *url.URL) string {
	if value.Port() != "" {
		return value.Port()
	}
	return strconv.Itoa(443)
}
