package proxy

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/nutgood/promproxy/config"
)

func Proxy(logger *slog.Logger, mux *http.ServeMux, upstreamName string, upstream *config.UpstreamConfig) error {

	logger.Info("proxying", "upstream", upstreamName, "url", upstream.URL)

	mux.Handle(fmt.Sprintf("/%s", upstreamName), proxyHandler(logger, upstream))

	return nil
}

func proxyHandler(logger *slog.Logger, upstream *config.UpstreamConfig) http.Handler {
	client := &http.Client{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequest(r.Method, upstream.URL, r.Body)
		if err != nil {
			logger.Error("failed to create request", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		for k, v := range upstream.Headers {
			req.Header.Set(k, v)
		}

		req.URL.RawQuery = r.URL.RawQuery

		resp, err := client.Do(req)
		if err != nil {
			logger.Error("failed to send request", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		defer resp.Body.Close()

		w.WriteHeader(resp.StatusCode)

		_, err = io.Copy(w, resp.Body)
	})
}
