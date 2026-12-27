package main

import (
	"fmt"
	"mime"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type byteRange struct {
	Start int64
	End   int64 // Exclusive
}

type downloadState struct {
	Ranges    []byteRange
	Covered   int64
	Completed bool
}

type TransferSnapshot struct {
	Completed int
	Current   int
	Sent      int64
	Total     int64
	Active    bool
	Done      bool
}

type TransferServer struct {
	files []CIAFile

	mu sync.Mutex

	states    []downloadState
	completed int
	active    []int

	clientIP string
}

func newTransferServer(files []CIAFile) *TransferServer {
	return &TransferServer{
		files:  files,
		states: make([]downloadState, len(files)),
		active: make([]int, len(files)),
	}
}

func fileURL(baseURL string, index, count int) string {
	if count == 1 {
		return baseURL + "/"
	}

	return fmt.Sprintf("%s/f/%d.cia", baseURL, index)
}

func (s *TransferServer) fileIndex(path string) (int, bool) {
	if path == "/" && len(s.files) == 1 {
		return 0, true
	}

	if !strings.HasPrefix(path, "/f/") ||
		!strings.HasSuffix(path, ".cia") {
		return 0, false
	}

	value := strings.TrimSuffix(
		strings.TrimPrefix(path, "/f/"),
		".cia",
	)

	index, err := strconv.Atoi(value)

	if err != nil || index < 0 || index >= len(s.files) {
		return 0, false
	}

	return index, true
}

func (s *TransferServer) beginTransfer(index int, remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Keep download accounting associated with one client.
	if s.clientIP == "" {
		s.clientIP = host
	}

	if s.clientIP != host {
		return false
	}

	s.active[index]++

	return true
}

func (s *TransferServer) endTransfer(index int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.active[index]--
}

// recordRange merges overlapping and adjacent byte intervals.
// A repeated request cannot count the same bytes twice.
func (s *TransferServer) recordRange(index int, start, end int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := &s.states[index]
	size := s.files[index].Size

	if state.Completed || start < 0 || end <= start || end > size {
		return
	}

	ranges := append(state.Ranges, byteRange{
		Start: start,
		End:   end,
	})

	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].Start < ranges[j].Start
	})

	merged := ranges[:0]

	for _, interval := range ranges {
		n := len(merged)

		if n == 0 || interval.Start > merged[n-1].End {
			merged = append(merged, interval)
			continue
		}

		if interval.End > merged[n-1].End {
			merged[n-1].End = interval.End
		}
	}

	var covered int64

	for _, interval := range merged {
		covered += interval.End - interval.Start
	}

	state.Ranges = merged
	state.Covered = covered

	if covered == size {
		state.Completed = true
		s.completed++
	}
}

func (s *TransferServer) Snapshot() TransferSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	current := 0

	for current < len(s.files) && s.states[current].Completed {
		current++
	}

	done := current == len(s.files)

	if done {
		current = len(s.files) - 1
	}

	active := false

	for _, count := range s.active {
		if count > 0 {
			active = true
			break
		}
	}

	return TransferSnapshot{
		Completed: s.completed,
		Current:   current,
		Sent:      s.states[current].Covered,
		Total:     s.files[current].Size,
		Active:    active,
		Done:      done && !active,
	}
}

// trackingWriter wraps Go's HTTP response writer to account for
// successfully written CIA bytes.
type trackingWriter struct {
	http.ResponseWriter

	server *TransferServer
	index  int
	size   int64

	status     int
	start      int64
	expected   int64
	written    int64
	valid      bool
	writeError bool
}

func (w *trackingWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *trackingWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}

	w.status = status

	switch status {
	case http.StatusOK:
		w.start = 0
		w.expected = w.size
		w.valid = true

	case http.StatusPartialContent:
		// Account for a single HTTP byte range.
		var start, end, total int64

		n, err := fmt.Sscanf(
			w.Header().Get("Content-Range"),
			"bytes %d-%d/%d",
			&start,
			&end,
			&total,
		)

		if err == nil && n == 3 &&
			total == w.size &&
			start >= 0 &&
			end >= start &&
			end < total {
			w.start = start
			w.expected = end - start + 1
			w.valid = true
		}
	}

	w.ResponseWriter.WriteHeader(status)
}

func (w *trackingWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}

	n, err := w.ResponseWriter.Write(data)

	if err != nil || n != len(data) {
		w.writeError = true
	}

	if w.valid && n > 0 {
		before := w.written
		w.written += int64(n)

		// Reserve the final byte until the response has been
		// completely written and flushed.
		progressEnd := w.written

		if progressEnd >= w.expected {
			progressEnd = w.expected - 1
		}

		if progressEnd > before {
			w.server.recordRange(
				w.index,
				w.start+before,
				w.start+progressEnd,
			)
		}
	}

	return n, err
}

func (w *trackingWriter) finish() {
	if !w.valid || w.writeError || w.written != w.expected {
		return
	}

	controller := http.NewResponseController(w.ResponseWriter)

	if err := controller.Flush(); err != nil {
		return
	}

	w.server.recordRange(
		w.index,
		w.start,
		w.start+w.expected,
	)
}

func (s *TransferServer) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	index, ok := s.fileIndex(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}

	item := s.files[index]

	file, err := os.Open(item.Path)
	if err != nil {
		http.Error(
			w,
			"CIA file is unavailable",
			http.StatusNotFound,
		)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.Error(w, "Cannot read file", http.StatusNotFound)
		return
	}

	if info.Size() != item.Size {
		http.Error(
			w,
			"File changed after server startup",
			http.StatusConflict,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/octet-stream",
	)

	w.Header().Set(
		"Content-Disposition",
		mime.FormatMediaType(
			"attachment",
			map[string]string{
				"filename": item.Name,
			},
		),
	)

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Accept-Ranges", "bytes")

	// Ignore multipart ranges, matching the original Python
	// implementation's single-range behavior.
	if strings.Contains(r.Header.Get("Range"), ",") {
		r = r.Clone(r.Context())
		r.Header.Del("Range")
	}

	// HEAD requests only retrieve metadata.
	// They must never count as a completed download.
	if r.Method == http.MethodHead {
		http.ServeContent(
			w,
			r,
			item.Name,
			info.ModTime(),
			file,
		)
		return
	}

	if !s.beginTransfer(index, r.RemoteAddr) {
		http.Error(
			w,
			"Another client is using this transfer session",
			http.StatusForbidden,
		)
		return
	}
	defer s.endTransfer(index)

	tracker := &trackingWriter{
		ResponseWriter: w,
		server:         s,
		index:          index,
		size:           item.Size,
	}

	http.ServeContent(
		tracker,
		r,
		item.Name,
		info.ModTime(),
		file,
	)

	if r.Context().Err() == nil {
		tracker.finish()
	}
}
