package file

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/reearth/reearthx/i18n"
	"github.com/reearth/reearthx/rerror"
)

// maxURLRedirects caps how many redirects FromURL follows.
const maxURLRedirects = 10

var (
	ErrInvalidURL            = rerror.NewE(i18n.T("URL is invalid"))
	ErrURLSchemeNotAllowed   = rerror.NewE(i18n.T("URL scheme must be http or https"))
	ErrURLDestinationBlocked = rerror.NewE(i18n.T("URL points to a non-public address"))
	ErrURLTooManyRedirects   = rerror.NewE(i18n.T("URL redirected too many times"))
)

// urlFetchClient fetches user-supplied URLs. It only connects to public
// addresses: the check runs on the IP that is actually dialed, for the first
// request and every redirect, so DNS rebinding cannot bypass it.
var urlFetchClient = newURLFetchClient()

func newURLFetchClient() *http.Client {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		Control:   checkDialAddr,
	}
	transport := &http.Transport{
		// No proxy: through a proxy the dialed address would be the proxy's,
		// and the destination check would no longer apply.
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{
		Timeout:       5 * time.Minute,
		Transport:     transport,
		CheckRedirect: checkRedirect,
	}
}

// validateURL checks the scheme, and rejects an IP literal host early. Host
// names are checked on the resolved IP when dialing (checkDialAddr).
func validateURL(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return ErrURLSchemeNotAllowed
	}
	host := u.Hostname()
	if host == "" {
		return ErrInvalidURL
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return nil // a host name
	}
	port := uint64(80)
	if u.Scheme == "https" {
		port = 443
	}
	if p := u.Port(); p != "" {
		if port, err = strconv.ParseUint(p, 10, 16); err != nil {
			return ErrInvalidURL
		}
	}
	if isPublicAddr(addr) || isAllowedForTesting(netip.AddrPortFrom(addr, uint16(port))) {
		return nil
	}
	return ErrURLDestinationBlocked
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxURLRedirects {
		return ErrURLTooManyRedirects
	}
	return validateURL(req.URL)
}

// checkDialAddr runs after DNS resolution and before the connection is made,
// so address is the IP that will actually be dialed.
func checkDialAddr(network, address string, _ syscall.RawConn) error {
	if network != "tcp4" && network != "tcp6" {
		return ErrURLDestinationBlocked
	}
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return ErrURLDestinationBlocked
	}
	if isPublicAddr(ap.Addr()) || isAllowedForTesting(ap) {
		return nil
	}
	return ErrURLDestinationBlocked
}

// fetchError turns a client error into the client-facing error when the URL
// was rejected, so the APIs answer 400 instead of 500.
func fetchError(err error) error {
	for _, e := range []error{ErrURLDestinationBlocked, ErrURLSchemeNotAllowed, ErrURLTooManyRedirects, ErrInvalidURL} {
		if errors.Is(err, e) {
			return e
		}
	}
	return rerror.ErrInternalBy(err)
}

// nonPublicPrefixes are ranges that are not publicly routable, or that embed
// or translate to an IPv4 address that may not be (NAT64, 6to4, Teredo),
// beyond what netip.Addr's Is* methods already cover.
var nonPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "this network"
	netip.MustParsePrefix("100.64.0.0/10"),   // shared address space (CGNAT)
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // TEST-NET-1
	netip.MustParsePrefix("192.88.99.0/24"),  // 6to4 relay anycast
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // TEST-NET-2
	netip.MustParsePrefix("203.0.113.0/24"),  // TEST-NET-3
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved, incl. 255.255.255.255
	netip.MustParsePrefix("::/96"),           // IPv4-compatible IPv6 (deprecated)
	netip.MustParsePrefix("64:ff9b::/96"),    // NAT64
	netip.MustParsePrefix("64:ff9b:1::/48"),  // local-use NAT64
	netip.MustParsePrefix("100::/64"),        // discard-only
	netip.MustParsePrefix("2001::/32"),       // Teredo
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
	netip.MustParsePrefix("2002::/16"),       // 6to4
	netip.MustParsePrefix("fec0::/10"),       // site-local (deprecated)
}

// isPublicAddr reports whether addr is a publicly routable unicast address.
// It blocks loopback, private (RFC 1918, ULA), link-local (incl. the cloud
// metadata address 169.254.169.254), unspecified, multicast and the other
// special-purpose ranges above, for IPv4 and IPv6, incl. IPv4-mapped IPv6.
func isPublicAddr(addr netip.Addr) bool {
	addr = addr.Unmap().WithZone("")
	if !addr.IsValid() ||
		addr.IsUnspecified() ||
		addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsMulticast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() {
		return false
	}
	for _, p := range nonPublicPrefixes {
		if p.Contains(addr) {
			return false
		}
	}
	return true
}

var (
	testAllowedMu    sync.RWMutex
	testAllowedAddrs = map[netip.AddrPort]struct{}{}
)

// AllowAddrForTesting lets FromURL connect to addr (exact IP and port) even
// though it is not public, so tests can fetch from a local httptest server.
// It returns a func that removes the exception. It panics outside a test
// binary, so it cannot be used to weaken the check in production.
func AllowAddrForTesting(addr netip.AddrPort) (remove func()) {
	if !testing.Testing() {
		panic("file.AllowAddrForTesting must only be called from tests")
	}
	addr = netip.AddrPortFrom(addr.Addr().Unmap(), addr.Port())
	testAllowedMu.Lock()
	testAllowedAddrs[addr] = struct{}{}
	testAllowedMu.Unlock()
	return func() {
		testAllowedMu.Lock()
		delete(testAllowedAddrs, addr)
		testAllowedMu.Unlock()
	}
}

func isAllowedForTesting(addr netip.AddrPort) bool {
	addr = netip.AddrPortFrom(addr.Addr().Unmap(), addr.Port())
	testAllowedMu.RLock()
	defer testAllowedMu.RUnlock()
	_, ok := testAllowedAddrs[addr]
	return ok
}
