package status

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodeCatcherFlushesStreams(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		header      http.Header
		wantFlushed bool
	}{
		{
			name:        "event stream",
			header:      http.Header{"Content-Type": {"text/event-stream; charset=utf-8"}, "Content-Length": {"13"}},
			wantFlushed: true,
		},
		{
			name:        "no content length",
			header:      http.Header{"Content-Type": {"application/x-ndjson"}},
			wantFlushed: true,
		},
		{
			name:        "content length",
			header:      http.Header{"Content-Type": {"text/plain"}, "Content-Length": {"13"}},
			wantFlushed: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			codeRanges, err := NewHTTPCodeRanges([]string{"400-499"})
			require.NoError(t, err)

			rec := httptest.NewRecorder()
			cc := newCodeCatcher(rec, codeRanges)
			copyHeader(cc.Header(), test.header)
			cc.WriteHeader(http.StatusOK)

			_, err = cc.Write([]byte("event: ping\n\n"))
			require.NoError(t, err)

			assert.Equal(t, test.wantFlushed, rec.Flushed)
			assert.Equal(t, "event: ping\n\n", rec.Body.String())
			assert.Equal(t, test.header.Get("Content-Length"), rec.Header().Get("Content-Length"))
		})
	}
}

func TestCodeCatcherDoesNotFlushACaughtCode(t *testing.T) {
	t.Parallel()

	codeRanges, err := NewHTTPCodeRanges([]string{"400-499"})
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	cc := newCodeCatcher(rec, codeRanges)
	cc.Header().Set("Content-Type", "text/event-stream")
	cc.WriteHeader(http.StatusUnauthorized)

	_, err = cc.Write([]byte("denied"))
	require.NoError(t, err)

	assert.False(t, rec.Flushed)
	assert.Empty(t, rec.Header())
	assert.Empty(t, rec.Body.String())
}
