package httpapi

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

func isServiceNavigation(r *http.Request) bool {
	if r.Method != http.MethodGet || r.Header.Get("Range") != "" {
		return false
	}
	switch r.Header.Get("Sec-Fetch-Dest") {
	case "document":
		return true
	case "":
		return strings.Contains(r.Header.Get("Accept"), "text/html")
	}
	return false
}

const returnScript = `<script defer src="/assets/authdock-return.js"></script>`

var headEnd = regexp.MustCompile(`(?i)</head\s*>`)

type serviceBody struct {
	io.Reader
	io.Closer
}

// Read only the document head, leaving the rest of the response streamed.
func addReturnButton(resp *http.Response) error {
	h := resp.Header
	typ, params, _ := mime.ParseMediaType(h.Get("Content-Type"))
	encoding := h.Get("Content-Encoding")
	if resp.StatusCode != 200 || typ != "text/html" || h.Get("Content-Disposition") != "" ||
		h.Get("Content-Range") != "" || (encoding != "" && encoding != "identity") ||
		strings.Contains(strings.ToLower(h.Get("Cache-Control")), "no-transform") {
		return nil
	}
	switch strings.ToLower(params["charset"]) {
	case "", "utf-8", "utf8", "us-ascii":
	default:
		return nil
	}
	original := resp.Body
	// Stop as soon as the head arrives, even on streamed HTML pages.
	const limit = 64 << 10
	start := make([]byte, 0, 4096)
	chunk := make([]byte, 4096)
	var end []int
	for len(start) < limit {
		n, err := original.Read(chunk[:min(len(chunk), limit-len(start))])
		start = append(start, chunk[:n]...)
		if err != nil && err != io.EOF {
			return err
		}
		end = headEnd.FindIndex(start)
		if end != nil || err == io.EOF {
			break
		}
	}
	if end == nil || bytes.Contains(start, []byte(returnScript)) {
		resp.Body = serviceBody{io.MultiReader(bytes.NewReader(start), original), original}
		return nil
	}
	resp.Body = serviceBody{io.MultiReader(
		bytes.NewReader(start[:end[0]]), strings.NewReader(returnScript),
		bytes.NewReader(start[end[0]:]), original,
	), original}
	if resp.ContentLength >= 0 {
		resp.ContentLength += int64(len(returnScript))
		h.Set("Content-Length", strconv.FormatInt(resp.ContentLength, 10))
	}
	for _, key := range []string{"ETag", "Last-Modified", "Accept-Ranges", "Content-MD5", "Digest", "Content-Digest", "Repr-Digest"} {
		h.Del(key)
	}
	return nil
}
