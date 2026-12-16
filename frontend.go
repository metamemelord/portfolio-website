package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func frontendAPIProxy(baseURL string) (gin.HandlerFunc, error) {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil, nil
	}
	target, err := url.Parse(baseURL)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") ||
		target.Hostname() == "" || target.User != nil || target.RawQuery != "" ||
		target.ForceQuery || target.Fragment != "" {
		return nil, fmt.Errorf("PORTFOLIO_API_BASE_URL must be an HTTP(S) backend root URL without credentials, a query, or a fragment")
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
		},
		ModifyResponse: func(response *http.Response) error {
			// Gin's CORS middleware already sets CORS headers on the outer response.
			response.Header.Del("Access-Control-Allow-Origin")
			response.Header.Del("Access-Control-Allow-Credentials")
			return nil
		},
	}
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path != "/api" && !strings.HasPrefix(path, "/api/") {
			c.Next()
			return
		}
		c.Abort()
		proxy.ServeHTTP(c.Writer, c.Request)
	}, nil
}

func startFrontend(ctx context.Context, apiOrigin string) (gin.HandlerFunc, <-chan error, error) {
	command := exec.CommandContext(ctx, "node", "ssr-server.mjs", apiOrigin)
	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := command.Start(); err != nil {
		return nil, nil, err
	}

	go forwardRendererStream("[SSR-ERR]", stderr)

	ready := make(chan string, 1)
	exited := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(stdout)
		line, readErr := reader.ReadString('\n')
		if readErr == nil || len(line) > 0 {
			ready <- strings.TrimSpace(line)
			forwardRendererStream("[SSR]", reader)
		}
		exited <- command.Wait()
	}()

	stopChild := func() {
		if command.Process != nil {
			_ = command.Process.Kill()
		}
		<-exited
	}

	var address string
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	select {
	case line := <-ready:
		port, err := strconv.ParseUint(line, 10, 16)
		if err != nil || port == 0 {
			stopChild()
			return nil, nil, fmt.Errorf("invalid renderer port %q", line)
		}
		address = net.JoinHostPort("127.0.0.1", line)
	case err := <-exited:
		return nil, nil, fmt.Errorf("renderer stopped during startup: %v", err)
	case <-startup.Done():
		stopChild()
		return nil, nil, startup.Err()
	}

	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: address})
	proxy.Transport = &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   2 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   64,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if (c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) ||
			path == "/api" || strings.HasPrefix(path, "/api/") {
			c.Status(http.StatusNotFound)
			return
		}
		proxy.ServeHTTP(c.Writer, c.Request)
	}, exited, nil
}

func forwardRendererStream(prefix string, r io.Reader) {
	reader := bufio.NewReader(r)
	for {
		line, err := reader.ReadString('\n')
		if trimmed := strings.TrimRight(line, "\r\n"); trimmed != "" {
			log.Printf("%s %s", prefix, trimmed)
		}
		if err != nil {
			return
		}
	}
}

var gzipWriterPool = sync.Pool{
	New: func() any {
		writer, _ := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
		return writer
	},
}

func gzipMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Add("Vary", "Accept-Encoding")
		if c.Request.Method == http.MethodHead || c.GetHeader("Range") != "" ||
			!acceptsGzip(strings.Join(c.Request.Header.Values("Accept-Encoding"), ",")) {
			c.Next()
			return
		}

		writer := &gzipResponseWriter{ResponseWriter: c.Writer}
		c.Writer = writer
		defer writer.Close()
		c.Next()
	}
}

func acceptsGzip(header string) bool {
	wildcard := false
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(part, ";")
		name = strings.TrimSpace(name)
		if !strings.EqualFold(name, "gzip") && name != "*" {
			continue
		}
		accepted := true
		for _, param := range strings.Split(params, ";") {
			key, value, found := strings.Cut(param, "=")
			if found && strings.EqualFold(strings.TrimSpace(key), "q") {
				quality, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				accepted = err == nil && quality > 0 && quality <= 1
			}
		}
		if name != "*" {
			return accepted
		}
		wildcard = accepted
	}
	return wildcard
}

func isCompressibleContentType(contentType string) bool {
	mediaType, _, _ := strings.Cut(contentType, ";")
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if strings.HasPrefix(mediaType, "text/") {
		return true
	}
	switch mediaType {
	case "application/javascript",
		"application/x-javascript",
		"application/json",
		"application/xml",
		"image/svg+xml":
		return true
	default:
		return false
	}
}

type gzipResponseWriter struct {
	gin.ResponseWriter
	gz         *gzip.Writer
	decided    bool
	shouldGzip bool
}

func (w *gzipResponseWriter) decide(status int, sample []byte) {
	if w.decided {
		return
	}
	w.decided = true

	if status == http.StatusNoContent || status == http.StatusNotModified ||
		status == http.StatusPartialContent || (status >= 100 && status < 200) {
		return
	}
	header := w.Header()
	if header.Get("Content-Encoding") != "" || header.Get("Content-Range") != "" {
		return
	}
	contentType := header.Get("Content-Type")
	if contentType == "" && len(sample) > 0 {
		contentType = http.DetectContentType(sample)
	}
	if !isCompressibleContentType(contentType) {
		return
	}

	header.Del("Content-Length")
	header.Set("Content-Encoding", "gzip")

	gz := gzipWriterPool.Get().(*gzip.Writer)
	gz.Reset(w.ResponseWriter)
	w.gz = gz
	w.shouldGzip = true
}

func (w *gzipResponseWriter) WriteHeader(code int) {
	w.ResponseWriter.WriteHeader(code)
	if !w.decided && w.Header().Get("Content-Type") != "" {
		w.decide(code, nil)
	}
}

func (w *gzipResponseWriter) WriteHeaderNow() {
	if !w.decided {
		status := w.Status()
		if status == 0 {
			status = http.StatusOK
		}
		w.decide(status, nil)
	}
	w.ResponseWriter.WriteHeaderNow()
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	if !w.decided {
		status := w.Status()
		if status == 0 {
			status = http.StatusOK
		}
		w.decide(status, data)
		w.ResponseWriter.WriteHeaderNow()
	}
	if w.shouldGzip {
		return w.gz.Write(data)
	}
	return w.ResponseWriter.Write(data)
}

func (w *gzipResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func (w *gzipResponseWriter) Flush() {
	if !w.decided {
		status := w.Status()
		if status == 0 {
			status = http.StatusOK
		}
		w.decide(status, nil)
	}
	if w.shouldGzip && w.gz != nil {
		_ = w.gz.Flush()
	}
	w.ResponseWriter.Flush()
}

func (w *gzipResponseWriter) Close() {
	if w.gz != nil {
		_ = w.gz.Close()
		w.gz.Reset(io.Discard)
		gzipWriterPool.Put(w.gz)
		w.gz = nil
	}
}
