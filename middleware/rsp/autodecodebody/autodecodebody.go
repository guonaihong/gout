package autodecodebody

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"io"
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/andybalholm/brotli"
)

func AutoDecodeBody(rsp *http.Response) (err error) {
	encoding := rsp.Header.Get("Content-Encoding")

	encoding = strings.ToLower(encoding)
	var out bytes.Buffer
	var rc io.ReadCloser
	switch encoding {
	case "gzip":
		// 显式设置 Accept-Encoding 时 net/http 不会自动解压。
		// 自动解压过的响应已移除 Content-Encoding，不会进入这里。
		if rsp.Body == http.NoBody {
			return nil
		}
		rc, err = gzip.NewReader(rsp.Body)
	case "compress":
		// compress 是一种浏览器基本不使用的压缩格式，暂不考虑支持
		return errors.New("gout:There is currently no plan to support the compress format")
	case "deflate":
		rc, err = zlib.NewReader(rsp.Body)
	case "br":
		rc = ioutil.NopCloser(brotli.NewReader(rsp.Body))
	default:
		return nil
	}

	if err != nil {
		return err
	}

	_, err = io.Copy(&out, rc)
	closeErr := rc.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	// 回调绑定响应体时可能再次执行中间件，避免重复解压。
	rsp.Header.Del("Content-Encoding")
	rsp.Header.Del("Content-Length")
	rsp.ContentLength = -1
	rsp.Uncompressed = true
	rsp.Body = ioutil.NopCloser(&out)
	return nil
}
