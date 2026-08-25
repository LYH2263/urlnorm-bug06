package urlparse

import (
    "strings"
)

func SplitUserHost(raw string) (user, hostport string) {
    at := strings.LastIndex(raw, "@")
    if at < 0 {
        return "", raw
    }
    return raw[:at], raw[at+1:]
}

func AuthorityParts(authority string) (host, port string) {
    if authority == "" {
        return "", ""
    }
    if strings.HasPrefix(authority, "[") {
        end := strings.Index(authority, "]")
        if end < 0 {
            return authority, ""
        }
        host = authority[1:end]
        rest := authority[end+1:]
        if strings.HasPrefix(rest, ":") {
            port = rest[1:]
        }
        return host, port
    }
    colon := strings.LastIndex(authority, ":")
    if colon < 0 {
        return authority, ""
    }
    host = authority[:colon]
    port = authority[colon+1:]
    return host, port
}

func NormalizeAuthority(host, port string) string {
    if port == "" {
        return host
    }
    return JoinHostPort(host, port)
}

func IsIPv6(host string) bool {
    return strings.Count(host, ":") >= 2
}

func StripBrackets(host string) string {
    if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
        return host[1 : len(host)-1]
    }
    return host
}
