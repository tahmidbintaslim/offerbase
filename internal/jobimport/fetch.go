// Package jobimport turns a job posting URL the user pasted into a job: one user-initiated fetch of a
// public page (or the ATS's public JSON API), behind an SSRF guard, size and time limits and an honest User-Agent.
package jobimport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"

	"github.com/offerbase/offerbase/internal/apperr"
)

const (
	UserAgent    = "OfferbaseBot/0.1 (+https://offerbase.tahmid.space/faq; fetches a single job page a user asked for)"
	maxBodyBytes = 3 << 20
	maxRedirects = 5
)

var (
	errBlocked = errors.New("address not allowed")
	errDenied  = errors.New("site does not allow automated reading")
)

// deniedNames are sites whose terms forbid automated access; matched against any host label but the TLD,
// so indeed.com, uk.indeed.com and indeed.co.uk all match.
var deniedNames = map[string]bool{"linkedin": true, "lnkd": true, "indeed": true, "glassdoor": true,
	"ziprecruiter": true, "monster": true}

func denied(host string) bool {
	labels := strings.Split(strings.ToLower(strings.TrimSuffix(host, ".")), ".")
	for _, l := range labels[:len(labels)-1] {
		if deniedNames[l] {
			return true
		}
	}
	return false
}

// Ranges that are not public but that netip's predicates don't cover.
var extraBlocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // CGNAT
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64 can reach private IPv4
}

// PublicOnly is the default dial guard: ports 80/443 on a public unicast address. It runs on the resolved
// address of every connection, so redirects and DNS rebinding are covered.
func PublicOnly(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil || (port != "80" && port != "443") {
		return errBlocked
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return errBlocked
	}
	ip = ip.Unmap()
	// IsGlobalUnicast excludes loopback, link-local, multicast, unspecified and broadcast; IsPrivate covers
	// 10/8, 172.16/12, 192.168/16 and fc00::/7 (ULA).
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return errBlocked
	}
	for _, p := range extraBlocked {
		if p.Contains(ip) {
			return errBlocked
		}
	}
	return nil
}

// NewClient returns the fetch client. guard checks each resolved "ip:port" before connecting; tests pass a
// permissive one because httptest servers listen on loopback.
func NewClient(guard func(address string) error) *http.Client {
	d := &net.Dialer{Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error { return guard(address) }}
	return &http.Client{
		Timeout: 15 * time.Second,
		// No Proxy: a proxy would make the guard check the proxy's address instead of the target's.
		Transport: &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second, MaxResponseHeaderBytes: 64 << 10},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return errBlocked
			}
			if denied(req.URL.Hostname()) {
				return errDenied
			}
			return nil
		},
	}
}

var (
	errNotAllowed = apperr.Invalid("That address can't be fetched. Paste a link to a public job posting.")
	errDeniedSite = apperr.New(apperr.KindUnprocessable,
		"This site doesn't allow automated reading. Save it with the Save to Offerbase browser extension, or copy the description and paste it instead.")
	errNoPosting = apperr.New(apperr.KindUnprocessable, "Couldn't find a single job posting on that page. Open the job itself and paste that link, or type the details in.")
)

// get fetches u and returns the body plus its Content-Type. Errors are client-facing and never contain page content.
func get(ctx context.Context, c *http.Client, u string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", errNotAllowed
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/json;q=0.9,*/*;q=0.5")
	resp, err := c.Do(req)
	if err != nil {
		var ne net.Error
		switch {
		case errors.Is(err, errDenied):
			return nil, "", errDeniedSite
		case errors.Is(err, errBlocked):
			return nil, "", errNotAllowed
		case errors.As(err, &ne) && ne.Timeout():
			return nil, "", apperr.New(apperr.KindUpstream, "Couldn't fetch that page: it took too long to respond")
		}
		return nil, "", apperr.New(apperr.KindUpstream, "Couldn't fetch that page")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return nil, "", apperr.New(apperr.KindUpstream, fmt.Sprintf("That posting isn't there any more (HTTP %d). Check the link, or type the details in.", resp.StatusCode))
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", apperr.New(apperr.KindUpstream, fmt.Sprintf("Couldn't fetch that page (HTTP %d)", resp.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		return nil, "", apperr.New(apperr.KindUpstream, "Couldn't fetch that page")
	}
	if len(body) > maxBodyBytes {
		return nil, "", apperr.New(apperr.KindUpstream, "That page is too large to import")
	}
	return body, resp.Header.Get("Content-Type"), nil
}
