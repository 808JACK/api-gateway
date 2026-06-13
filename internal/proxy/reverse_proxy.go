package proxy

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)


type ReverseProxy struct {
	client *http.Client
}

func New() *ReverseProxy {
	return &ReverseProxy{
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}


func (p *ReverseProxy) Forward(w http.ResponseWriter, r *http.Request, targetBase string) {
	targetURL := targetBase + r.RequestURI

	log.Printf("[proxy] %s %s → %s", r.Method, r.RequestURI, targetURL)

	outReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("gateway: failed to create upstream request: %v", err), http.StatusInternalServerError)
		return
	}

	copyHeaders(outReq.Header, r.Header)

	outReq.Header.Set("X-Forwarded-For", r.RemoteAddr)
	outReq.Header.Set("X-Forwarded-Host", r.Host)
	outReq.Header.Set("X-Forwarded-Proto", scheme(r))

	resp, err := p.client.Do(outReq)
	if err != nil {
		http.Error(w, fmt.Sprintf("gateway: upstream error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)

	written, err := io.Copy(w, resp.Body)
	if err != nil {
		log.Printf("[proxy] error streaming response body after %d bytes: %v", written, err)
		return
	}

	log.Printf("[proxy] %s %s → %d (%d bytes)", r.Method, r.RequestURI, resp.StatusCode, written)
}

func copyHeaders(dst, src http.Header) {
	for key, values := range src {
		for _, v := range values {
			dst.Add(key, v)
		}
	}
}

func scheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	return "http"
}
