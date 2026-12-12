package failover

import (
	"bufio"
	"fmt"
	"net"
	"net/http"

	"github.com/andrewbytecoder/nmq/pkg/types"
)

type responseWriter struct {
	http.ResponseWriter

	needFallback    bool
	written         bool
	header          http.Header
	statusCodeRange types.HTTPCodeRanges
}

func (r *responseWriter) Write(b []byte) (int, error) {
	if !r.written {
		r.WriteHeader(http.StatusOK)
	}

	if r.needFallback {
		return len(b), nil
	}

	return r.ResponseWriter.Write(b)
}

func (r *responseWriter) Header() http.Header {
	if r.header == nil {
		r.header = make(http.Header)
	}
	return r.header
}

func (r *responseWriter) WriteHeader(statusCode int) {
	if statusCode >= 100 && statusCode <= 199 && statusCode != http.StatusSwitchingProtocols {
		clear(r.header)

		return
	}

	if !r.written {
		r.written = true
		r.needFallback = r.statusCodeRange.Contains(statusCode)

		if !r.needFallback {
			for key, values := range r.header {
				for _, value := range values {
					r.ResponseWriter.Header().Add(key, value)
				}
			}
			r.ResponseWriter.WriteHeader(statusCode)
		}
	}
}

func (r *responseWriter) Flush() {
	flusher, ok := r.ResponseWriter.(http.Flusher)
	if !ok {
		return
	}
	flusher.Flush()
}

func (r *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("ResponseWriter does not implement http.Hijacker")
	}
	return hj.Hijack()
}
