package main

import (
	"bytes"
	"context"
	"html"
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/duxweb/aula"
	"github.com/duxweb/runa/route"
)

var adminShellTitle = regexp.MustCompile(`(?is)<title>.*?</title>`)

// frontendTitleModule rewrites the admin HTML shell with the saved site
// name, so browser tabs, refreshes and shared link previews show it instead
// of the configured application name.
type frontendTitleModule struct{}

func (frontendTitleModule) Name() string { return "frontend-title" }

func (frontendTitleModule) Register(_ context.Context, kit *aula.Kit) error {
	for _, item := range kit.RouteRegistry().Routes() {
		if item.Method != http.MethodGet {
			continue
		}
		if item.FullPath != "/admin/{page...}" && item.Path != "/admin/{page...}" {
			continue
		}
		item.Use(frontendTitleMiddleware(kit))
	}
	return nil
}

func frontendTitleMiddleware(kit *aula.Kit) route.Middleware {
	return func(next route.Handler) route.Handler {
		return func(ctx *route.Context) error {
			if path.Ext(ctx.Request().URL.Path) != "" {
				return next(ctx)
			}
			// Read saved settings directly: the setting definition's default
			// is the sign-in title, while the configured application name is
			// already the shell's default title.
			values, err := aula.Request(ctx.Context(), kit, aula.SettingsGet, aula.SettingValuesInput{Keys: []string{"site.title"}})
			if err != nil {
				return next(ctx)
			}
			title := strings.TrimSpace(values["site.title"])
			if title == "" {
				return next(ctx)
			}
			request := ctx.Request().WithContext(ctx.Context())
			writer := &shellResponseWriter{}
			clone := ctx.Clone(writer, request, nil)
			if err := next(clone); err != nil {
				return err
			}
			body := writer.body.Bytes()
			if adminShellTitle.Match(body) {
				replacement := []byte("<title>" + html.EscapeString(title) + "</title>")
				body = adminShellTitle.ReplaceAllLiteral(body, replacement)
			}
			if writer.status == 0 {
				writer.status = http.StatusOK
			}
			header := ctx.Response().Header()
			for key, values := range writer.header {
				header[key] = append([]string(nil), values...)
			}
			header.Del("Content-Length")
			ctx.Response().WriteHeader(writer.status)
			_, err = ctx.Response().Write(body)
			return err
		}
	}
}

type shellResponseWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *shellResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *shellResponseWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func (w *shellResponseWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(data)
}
