package file

import (
	"context"
	"io"
	"mime"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromURL(t *testing.T) {
	ctx := context.Background()

	// urlFetchClient has its own transport, so mock that client, not the default one
	httpmock.ActivateNonDefault(urlFetchClient)
	defer httpmock.DeactivateAndReset()

	t.Run("with gzip encoding", func(t *testing.T) {
		URL := "https://cms.com/xyz/test.txt.gz"
		f := lo.Must(os.Open("testdata/test.txt"))
		defer func(f *os.File) {
			err := f.Close()
			if err != nil {
				t.Fatalf("failed to close file: %v", err)
			}
		}(f)
		z := lo.Must(io.ReadAll(f))

		httpmock.RegisterResponder("GET", URL, func(r *http.Request) (*http.Response, error) {
			res := httpmock.NewBytesResponse(200, z)
			res.Header.Set("Content-Type", mime.TypeByExtension(path.Ext(URL)))
			res.Header.Set("Content-Length", "123")
			res.Header.Set("Content-Encoding", "gzip")
			return res, nil
		})

		got, err := FromURL(ctx, URL)
		assert.NoError(t, err)
		assert.Equal(t, "gzip", got.ContentEncoding)
	})

	t.Run("normal", func(t *testing.T) {
		URL := "https://cms.com/xyz/test.txt"
		f := lo.Must(os.Open("testdata/test.txt"))
		defer func(f *os.File) {
			err := f.Close()
			if err != nil {
				t.Fatalf("failed to close file: %v", err)
			}
		}(f)
		z := lo.Must(io.ReadAll(f))

		httpmock.RegisterResponder("GET", URL, func(r *http.Request) (*http.Response, error) {
			res := httpmock.NewBytesResponse(200, z)
			res.Header.Set("Content-Type", mime.TypeByExtension(path.Ext(URL)))
			res.Header.Set("Content-Length", "123")
			res.Header.Set("Content-Disposition", `attachment; filename="filename.txt"`)
			return res, nil
		})

		expected := File{Name: "filename.txt", Content: f, Size: 123}

		got, err := FromURL(ctx, URL)
		assert.NoError(t, err)
		assert.Equal(t, expected.Name, got.Name)
		assert.Equal(t, z, lo.Must(io.ReadAll(got.Content)))

		httpmock.RegisterResponder("GET", URL, func(r *http.Request) (*http.Response, error) {
			res := httpmock.NewBytesResponse(200, z)
			res.Header.Set("Content-Type", mime.TypeByExtension(path.Ext(URL)))
			return res, nil
		})

		expected = File{Name: "test.txt", Content: f, Size: 0}

		got, err = FromURL(ctx, URL)
		assert.NoError(t, err)
		assert.Equal(t, expected.Name, got.Name)
		assert.Equal(t, z, lo.Must(io.ReadAll(got.Content)))
	})
}

type closeTrackingBody struct {
	io.Reader
	closed bool
}

func (b *closeTrackingBody) Close() error {
	b.closed = true
	return nil
}

func TestFromURL_Error(t *testing.T) {
	ctx := context.Background()

	// urlFetchClient has its own transport, so mock that client, not the default one
	httpmock.ActivateNonDefault(urlFetchClient)
	defer httpmock.DeactivateAndReset()

	tests := []struct {
		name            string
		status          int
		contentEncoding string
	}{
		{name: "300 multiple choices", status: http.StatusMultipleChoices},
		{name: "404 not found", status: http.StatusNotFound},
		{name: "unsupported content encoding", status: http.StatusOK, contentEncoding: "br"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			URL := "https://cms.com/xyz/error.txt"
			body := &closeTrackingBody{Reader: strings.NewReader("body")}
			httpmock.RegisterResponder("GET", URL, func(r *http.Request) (*http.Response, error) {
				res := httpmock.NewStringResponse(tt.status, "")
				res.Body = body
				if tt.contentEncoding != "" {
					res.Header.Set("Content-Encoding", tt.contentEncoding)
				}
				return res, nil
			})

			got, err := FromURL(ctx, URL)
			assert.Error(t, err)
			assert.Nil(t, got)
			assert.True(t, body.closed, "response body should be closed")
		})
	}
}

func TestIsPublicAddr(t *testing.T) {
	public := []string{
		"8.8.8.8",
		"1.1.1.1",
		"93.184.216.34",
		"2001:4860:4860::8888",
		"2606:4700:4700::1111",
		"::ffff:8.8.8.8", // IPv4-mapped public address
	}
	for _, s := range public {
		assert.True(t, isPublicAddr(netip.MustParseAddr(s)), s)
	}

	blocked := []string{
		// IPv4
		"0.0.0.0",
		"0.1.2.3",
		"127.0.0.1",
		"127.1.2.3",
		"10.0.0.1",
		"172.16.0.1",
		"172.31.255.255",
		"192.168.1.1",
		"169.254.169.254", // cloud metadata
		"169.254.0.1",
		"100.64.0.1",
		"192.0.0.1",
		"192.0.2.1",
		"198.18.0.1",
		"198.51.100.1",
		"203.0.113.1",
		"224.0.0.1",
		"239.255.255.250",
		"240.0.0.1",
		"255.255.255.255",
		// IPv6
		"::",
		"::1",
		"fc00::1",
		"fd00:ec2::254", // AWS metadata over IPv6
		"fe80::1",
		"fe80::1%eth0",
		"fec0::1",
		"ff02::1",
		"ff05::1",
		"2001:db8::1",
		"100::1",
		// IPv4 embedded in IPv6
		"::ffff:127.0.0.1",
		"::ffff:10.0.0.1",
		"::ffff:169.254.169.254",
		"::127.0.0.1",
		"64:ff9b::a9fe:a9fe",
		"2002:7f00:1::1",
		"2001:0:4136:e378:8000:63bf:3fff:fdd2",
	}
	for _, s := range blocked {
		assert.False(t, isPublicAddr(netip.MustParseAddr(s)), s)
	}

	assert.False(t, isPublicAddr(netip.Addr{}), "zero value")
}

func TestCheckDialAddr(t *testing.T) {
	assert.NoError(t, checkDialAddr("tcp4", "93.184.216.34:443", nil))
	assert.NoError(t, checkDialAddr("tcp6", "[2001:4860:4860::8888]:443", nil))

	assert.ErrorIs(t, checkDialAddr("tcp4", "127.0.0.1:80", nil), ErrURLDestinationBlocked)
	assert.ErrorIs(t, checkDialAddr("tcp4", "169.254.169.254:80", nil), ErrURLDestinationBlocked)
	assert.ErrorIs(t, checkDialAddr("tcp6", "[::1]:80", nil), ErrURLDestinationBlocked)
	assert.ErrorIs(t, checkDialAddr("tcp6", "[::ffff:127.0.0.1]:80", nil), ErrURLDestinationBlocked)
	assert.ErrorIs(t, checkDialAddr("tcp6", "[fe80::1%eth0]:80", nil), ErrURLDestinationBlocked)
	assert.ErrorIs(t, checkDialAddr("udp4", "8.8.8.8:53", nil), ErrURLDestinationBlocked)
	assert.ErrorIs(t, checkDialAddr("tcp4", "not-an-address", nil), ErrURLDestinationBlocked)

	// the test-only exception is for the exact IP and port
	remove := AllowAddrForTesting(netip.MustParseAddrPort("127.0.0.1:8080"))
	assert.NoError(t, checkDialAddr("tcp4", "127.0.0.1:8080", nil))
	assert.ErrorIs(t, checkDialAddr("tcp4", "127.0.0.1:8081", nil), ErrURLDestinationBlocked)
	remove()
	assert.ErrorIs(t, checkDialAddr("tcp4", "127.0.0.1:8080", nil), ErrURLDestinationBlocked)
}

// newCountingServer starts a loopback server that counts the requests it gets.
func newCountingServer(t *testing.T, h http.HandlerFunc) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func allowServer(t *testing.T, srv *httptest.Server) {
	t.Helper()
	remove := AllowAddrForTesting(srv.Listener.Addr().(*net.TCPAddr).AddrPort())
	t.Cleanup(remove)
}

func TestFromURL_BlockedDestinations(t *testing.T) {
	ctx := context.Background()
	ok := func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("internal-only")) }

	t.Run("loopback server is not fetched", func(t *testing.T) {
		srv, hits := newCountingServer(t, ok)

		got, err := FromURL(ctx, srv.URL+"/secret.txt")
		assert.ErrorIs(t, err, ErrURLDestinationBlocked)
		assert.Nil(t, got)
		assert.Equal(t, int32(0), hits.Load())
	})

	t.Run("literal non-public addresses", func(t *testing.T) {
		for _, u := range []string{
			"http://127.0.0.1/",
			"http://localhost/",
			"http://[::1]/",
			"http://[::ffff:127.0.0.1]/",
			"http://169.254.169.254/latest/meta-data/",
			"http://10.0.0.1/",
			"http://0.0.0.0/",
		} {
			got, err := FromURL(ctx, u)
			assert.ErrorIs(t, err, ErrURLDestinationBlocked, u)
			assert.Nil(t, got, u)
		}
	})

	t.Run("only http and https", func(t *testing.T) {
		for _, u := range []string{"file:///etc/passwd", "ftp://example.com/a.txt", "gopher://example.com/", "//example.com/a.txt"} {
			got, err := FromURL(ctx, u)
			assert.ErrorIs(t, err, ErrURLSchemeNotAllowed, u)
			assert.Nil(t, got, u)
		}
	})

	t.Run("invalid URL", func(t *testing.T) {
		for _, u := range []string{"http://[::1", "http:///no-host"} {
			got, err := FromURL(ctx, u)
			assert.ErrorIs(t, err, ErrInvalidURL, u)
			assert.Nil(t, got, u)
		}
	})

	t.Run("redirect to a loopback server is not followed", func(t *testing.T) {
		target, targetHits := newCountingServer(t, ok)
		redirector, _ := newCountingServer(t, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL+"/secret.txt", http.StatusFound)
		})
		allowServer(t, redirector)

		got, err := FromURL(ctx, redirector.URL+"/a.txt")
		assert.ErrorIs(t, err, ErrURLDestinationBlocked)
		assert.Nil(t, got)
		assert.Equal(t, int32(0), targetHits.Load())
	})

	t.Run("redirect to the metadata address is not followed", func(t *testing.T) {
		redirector, _ := newCountingServer(t, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
		})
		allowServer(t, redirector)

		got, err := FromURL(ctx, redirector.URL+"/a.txt")
		assert.ErrorIs(t, err, ErrURLDestinationBlocked)
		assert.Nil(t, got)
	})

	t.Run("redirect to another scheme is not followed", func(t *testing.T) {
		redirector, _ := newCountingServer(t, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "file:///etc/passwd", http.StatusFound)
		})
		allowServer(t, redirector)

		got, err := FromURL(ctx, redirector.URL+"/a.txt")
		assert.ErrorIs(t, err, ErrURLSchemeNotAllowed)
		assert.Nil(t, got)
	})

	t.Run("redirects are capped", func(t *testing.T) {
		loop, hits := newCountingServer(t, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/loop", http.StatusFound)
		})
		allowServer(t, loop)

		got, err := FromURL(ctx, loop.URL+"/loop")
		assert.ErrorIs(t, err, ErrURLTooManyRedirects)
		assert.Nil(t, got)
		assert.Equal(t, int32(maxURLRedirects), hits.Load())
	})

	t.Run("an allowed server is fetched, following redirects", func(t *testing.T) {
		srv, _ := newCountingServer(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/old.txt" {
				http.Redirect(w, r, "/data.txt", http.StatusFound)
				return
			}
			_, _ = w.Write([]byte("hello"))
		})
		allowServer(t, srv)

		got, err := FromURL(ctx, srv.URL+"/old.txt")
		require.NoError(t, err)
		defer func() { _ = got.Content.Close() }()
		assert.Equal(t, "old.txt", got.Name)
		assert.Equal(t, []byte("hello"), lo.Must(io.ReadAll(got.Content)))
	})
}
