package autodecodebody

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"io/ioutil"
	"net/http"
	"testing"

	"github.com/andybalholm/brotli"
	"github.com/stretchr/testify/assert"
)

func TestAutoDecodeBody(t *testing.T) {
	// https://developer.mozilla.org/zh-CN/docs/web/http/headers/content-encoding
	data := "test auto decode boyd function"
	for _, rsp := range []http.Response{
		// gzip
		func() (rv http.Response) {
			rv.Header = make(http.Header)
			rv.Header.Set("Content-Encoding", "GZip")
			var b bytes.Buffer
			w := gzip.NewWriter(&b)
			_, err := w.Write([]byte(data))
			assert.NoError(t, err)
			assert.NoError(t, w.Close())
			rv.Body = ioutil.NopCloser(&b)
			return
		}(),
		// deflate
		func() (rv http.Response) {

			rv.Header = make(map[string][]string)
			rv.Header.Set("Content-Encoding", "deflate")
			var b bytes.Buffer
			w := zlib.NewWriter(&b)
			_, err := w.Write([]byte(data))
			assert.NoError(t, err)
			w.Close()

			rv.Body = ioutil.NopCloser(&b)
			return
		}(),
		// br
		func() (rv http.Response) {
			rv.Header = make(map[string][]string)
			rv.Header.Set("Content-Encoding", "br")
			var b bytes.Buffer
			w := brotli.NewWriter(&b)
			_, err := w.Write([]byte(data))
			assert.NoError(t, err)
			w.Flush()
			w.Close()
			rv.Body = ioutil.NopCloser(&b)
			return
		}(),
	} {

		rsp.Header.Set("Content-Length", "123")
		assert.NoError(t, AutoDecodeBody(&rsp))
		assert.True(t, rsp.Uncompressed)
		assert.Empty(t, rsp.Header.Get("Content-Encoding"))
		assert.Empty(t, rsp.Header.Get("Content-Length"))
		assert.Equal(t, int64(-1), rsp.ContentLength)
		assert.NoError(t, AutoDecodeBody(&rsp))
		all, err := ioutil.ReadAll(rsp.Body)
		assert.NoError(t, err)
		assert.Equal(t, []byte(data), all)
	}
}

func TestAutoDecodeBodyInvalidGzip(t *testing.T) {
	rsp := &http.Response{Header: make(http.Header)}
	rsp.Header.Set("Content-Encoding", "gzip")
	rsp.Body = ioutil.NopCloser(bytes.NewBufferString("not a gzip stream"))
	assert.Error(t, AutoDecodeBody(rsp))
}

func TestAutoDecodeBodyNoBody(t *testing.T) {
	rsp := &http.Response{Header: make(http.Header), Body: http.NoBody}
	rsp.Header.Set("Content-Encoding", "gzip")
	assert.NoError(t, AutoDecodeBody(rsp))
}
