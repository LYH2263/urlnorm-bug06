package urlparse

import (
	"errors"
	"net/url"
	"strings"
)

var errEmptyURL = errors.New("urlparse: empty url")

type Parts struct {
	Scheme   string
	Host     string
	Port     string
	Path     string
	RawQuery string
	Fragment string
	User     string
}

func Split(raw string) (Parts, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Parts{}, errEmptyURL
	}
	u, err := url.Parse(raw)
	if err != nil {
		return Parts{}, err
	}
	host := u.Hostname()
	port := u.Port()
	return Parts{
		Scheme:   strings.ToLower(u.Scheme),
		Host:     host,
		Port:     port,
		Path:     u.Path,
		RawQuery: u.RawQuery,
		Fragment: u.Fragment,
		User:     u.User.Username(),
	}, nil
}

func HasScheme(raw string) bool {
	i := strings.Index(raw, "://")
	return i > 0
}

func EnsureScheme(raw, defaultScheme string) string {
	if HasScheme(raw) {
		return raw
	}
	if defaultScheme == "" {
		defaultScheme = "https"
	}
	if strings.HasPrefix(raw, "//") {
		return defaultScheme + ":" + raw
	}
	return defaultScheme + "://" + raw
}

func JoinHostPort(host, port string) string {
	if port == "" {
		return host
	}
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	return host + ":" + port
}

func PathSegments(path string) []string {
	if path == "" || path == "/" {
		return nil
	}
	segs := strings.Split(strings.Trim(path, "/"), "/")
	out := make([]string, 0, len(segs))
	for _, s := range segs {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func RebuildPath(segs []string, trailingSlash bool) string {
	if len(segs) == 0 {
		if trailingSlash {
			return "/"
		}
		return ""
	}
	var b strings.Builder
	b.WriteByte('/')
	b.WriteString(strings.Join(segs, "/"))
	if trailingSlash {
		b.WriteByte('/')
	}
	return b.String()
}
