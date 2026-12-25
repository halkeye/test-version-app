package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"runtime/debug"

	versionv1 "app/gen/version/v1"
	"app/gen/version/v1/versionv1connect"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/validate"
)

type VersionServer struct{}

func (s *VersionServer) Version(_ context.Context, _ *versionv1.VersionRequest) (*versionv1.VersionResponse, error) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil, connect.Errorf(connect.CodeInternal, "an error happened")
	}

	res := &versionv1.VersionResponse{}

	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			res.Commit = setting.Value
		}
		if setting.Key == "vcs.time" {
			res.BuildTime = setting.Value
		}
	}

	return res, nil
}

func main() {
	versionServer := &VersionServer{}
	server := connect.NewServer(
		// Validation via Protovalidate is almost always recommended
		validate.NewServerInterceptor(),
	)
	versionv1connect.RegisterVersionServiceHandler(server, versionServer)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)
	// {$} matches only the root path, so other unknown paths still 404.
	mux.Handle("GET /{$}", http.RedirectHandler("https://github.com/halkeye/test-version-app", http.StatusFound))
	p := new(http.Protocols)
	p.SetHTTP1(true)
	// Use h2c so we can serve HTTP/2 without TLS.
	p.SetUnencryptedHTTP2(true)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	s := http.Server{
		Addr:      ":" + port,
		Handler:   mux,
		Protocols: p,
	}
	log.Fatal(s.ListenAndServe())
}
