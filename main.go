package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"time"

	versionv1 "app/gen/version/v1"
	"app/gen/version/v1/versionv1connect"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/validate"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type VersionServer struct{}

var BuildTime string

func (s *VersionServer) Version(ctx context.Context, _ *versionv1.VersionRequest) (*versionv1.VersionResponse, error) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil, connect.Errorf(connect.CodeInternal, "an error happened")
	}

	res := &versionv1.VersionResponse{}

	// Prefer the build time stamped in with -ldflags; it is when the binary was actually built.
	if BuildTime != "" {
		buildTime, err := time.Parse(time.RFC3339, BuildTime)
		if err != nil {
			slog.ErrorContext(ctx, "Error parsing BuildTime", "buildTime", BuildTime, "err", err)
		} else {
			res.BuildTime = timestamppb.New(buildTime)
		}
	}

	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			res.Commit = setting.Value
		}
		// vcs.time is the commit time, only used when no build time was stamped in.
		if setting.Key == "vcs.time" && res.BuildTime == nil {
			buildTime, err := time.Parse(time.RFC3339, setting.Value)
			if err != nil {
				slog.ErrorContext(ctx, "Error parsing vcs.time", "buildTime", setting.Value, "err", err)
				continue
			}
			res.BuildTime = timestamppb.New(buildTime)
		}
	}

	// Builds without a .git directory (such as App Platform Dockerfile builds) have no vcs info,
	// so fall back to the commit the platform provides at runtime.
	if res.Commit == "" {
		res.Commit = os.Getenv("COMMIT_HASH")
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
