package proxy

import (
	"bytes"
	"crypto/tls"

	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/elazarl/goproxy"
	"webarchiver/pkg/storage"
)

type Mode string

const (
	ModePassThrough Mode = "Pass-Through"
	ModeRecord      Mode = "Record"
	ModeArchive     Mode = "Archive"
)

type Engine struct {
	Proxy   *goproxy.ProxyHttpServer
	Storage *storage.Storage

	modeMutex sync.RWMutex
	mode      Mode
}

func NewEngine(caCert *tls.Certificate, store *storage.Storage) *Engine {
	p := goproxy.NewProxyHttpServer()
	p.Verbose = false

	if caCert != nil {
		goproxy.GoproxyCa = *caCert
		goproxy.OkConnect = &goproxy.ConnectAction{Action: goproxy.ConnectAccept, TLSConfig: goproxy.TLSConfigFromCA(caCert)}
		goproxy.MitmConnect = &goproxy.ConnectAction{Action: goproxy.ConnectMitm, TLSConfig: goproxy.TLSConfigFromCA(caCert)}
		goproxy.HTTPMitmConnect = &goproxy.ConnectAction{Action: goproxy.ConnectHTTPMitm, TLSConfig: goproxy.TLSConfigFromCA(caCert)}
		goproxy.RejectConnect = &goproxy.ConnectAction{Action: goproxy.ConnectReject, TLSConfig: goproxy.TLSConfigFromCA(caCert)}
	}

	engine := &Engine{
		Proxy:   p,
		Storage: store,
		mode:    ModePassThrough,
	}

	// Always MITM HTTPS requests so we can record or serve from cache.
	p.OnRequest().HandleConnect(goproxy.AlwaysMitm)

	p.OnRequest().DoFunc(engine.handleRequest)
	p.OnResponse().DoFunc(engine.handleResponse)

	return engine
}

func (e *Engine) SetMode(mode Mode) {
	e.modeMutex.Lock()
	defer e.modeMutex.Unlock()
	e.mode = mode
}

func (e *Engine) GetMode() Mode {
	e.modeMutex.RLock()
	defer e.modeMutex.RUnlock()
	return e.mode
}

func (e *Engine) handleRequest(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
	mode := e.GetMode()
	if mode == ModePassThrough || mode == ModeRecord {
		return req, nil // Continue to fetch from internet
	}

	if mode == ModeArchive {
		url := req.URL.String()
		archivedRes, err := e.Storage.GetResponse(url, req.Method)
		if err != nil {
			log.Printf("Error fetching archived response for %s: %v", url, err)
			return req, goproxy.NewResponse(req, goproxy.ContentTypeText, http.StatusInternalServerError, "Internal Server Error")
		}

		if archivedRes != nil {
			bodyBytes, err := e.Storage.ReadBlob(archivedRes.BlobHash)
			if err != nil {
				log.Printf("Error reading blob for %s: %v", url, err)
				return req, goproxy.NewResponse(req, goproxy.ContentTypeText, http.StatusInternalServerError, "Internal Server Error")
			}

			resp := &http.Response{
				StatusCode:    archivedRes.Status,
				ProtoMajor:    1,
				ProtoMinor:    1,
				Header:        archivedRes.ResHeaders,
				Body:          io.NopCloser(bytes.NewBuffer(bodyBytes)),
				ContentLength: int64(len(bodyBytes)),
				Request:       req,
			}
			return req, resp
		}

		// Fallback to offline page
		offlineHTML := `
		<!DOCTYPE html>
		<html>
		<head>
			<title>WebArchiver - Offline</title>
			<style>
				body { font-family: sans-serif; text-align: center; padding: 50px; background-color: #f0f0f0; color: #333; }
				h1 { color: #555; }
			</style>
		</head>
		<body>
			<h1>WebArchiver</h1>
			<h2>Content Not Found in Archive</h2>
			<p>The requested URL (<code>` + url + `</code>) is not available in your local archive.</p>
			<p>Please switch to <b>Record</b> or <b>Pass-Through</b> mode to fetch it from the internet.</p>
		</body>
		</html>
		`
		return req, goproxy.NewResponse(req, "text/html", http.StatusServiceUnavailable, offlineHTML)
	}

	return req, nil
}

func (e *Engine) handleResponse(resp *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
	mode := e.GetMode()
	if mode != ModeRecord || resp == nil {
		return resp
	}

	// Read body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		return resp
	}

	// Replace body so the client still gets it
	resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Save to Storage asynchronously to not block the proxy
	go func(bodyData []byte, reqMethod, reqURL string, reqHeader, resHeader http.Header, resStatus int) {
		// Save blob
		blobHash, err := e.Storage.SaveBlob(bodyData)
		if err != nil {
			log.Printf("Error saving blob: %v", err)
			return
		}

		// Prepare metadata
		contentType := resHeader.Get("Content-Type")
		if contentType == "" {
			contentType = "application/octet-stream"
		} else {
			contentType = strings.Split(contentType, ";")[0]
		}

		archivedRes := &storage.ArchivedResponse{
			URL:        reqURL,
			Method:     reqMethod,
			ReqHeaders: reqHeader,
			Status:     resStatus,
			ResHeaders: resHeader,
			MimeType:   strings.TrimSpace(contentType),
			BlobHash:   blobHash,
		}

		if err := e.Storage.SaveResponse(archivedRes); err != nil {
			log.Printf("Error saving response metadata: %v", err)
		}
	}(bodyBytes, ctx.Req.Method, ctx.Req.URL.String(), ctx.Req.Header, resp.Header, resp.StatusCode)

	return resp
}
