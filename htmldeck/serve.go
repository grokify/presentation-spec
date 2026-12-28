package htmldeck

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// servedDir serves dir over HTTP on an OS-assigned loopback port for the
// lifetime of the returned stop function. Callers must call stop once done.
func servedDir(dir string) (baseURL string, stop func(context.Context) error, err error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, fmt.Errorf("htmldeck: failed to open a local port to serve %q: %w", dir, err)
	}

	srv := &http.Server{
		Handler:           http.FileServer(http.Dir(dir)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
			errCh <- serveErr
		}
	}()

	addr := ln.Addr().(*net.TCPAddr)
	return fmt.Sprintf("http://127.0.0.1:%d", addr.Port), srv.Shutdown, nil
}

// resolveBaseURL returns the URL to navigate to, serving opts.Dist if set.
// The returned stop func is a no-op when opts.URL was used instead.
func resolveBaseURL(opts Options) (baseURL string, stop func(context.Context) error, err error) {
	switch {
	case opts.Dist != "" && opts.URL != "":
		return "", nil, fmt.Errorf("htmldeck: Options.Dist and Options.URL are mutually exclusive")
	case opts.Dist != "":
		return servedDir(opts.Dist)
	case opts.URL != "":
		return opts.URL, func(context.Context) error { return nil }, nil
	default:
		return "", nil, fmt.Errorf("htmldeck: one of Options.Dist or Options.URL is required")
	}
}
