package hostnorm

import (
    "strings"
    "unicode"
)

var defaultPorts = map[string]string{
    "http":  "80",
    "https": "443",
    "ws":    "80",
    "wss":   "443",
    "ftp":   "21",
}

func Lowercase(host string) string {
    return strings.ToLower(strings.TrimSpace(host))
}

func StripWWW(host string) string {
    h := Lowercase(host)
    for _, prefix := range []string{"www.", "www2.", "m."} {
        if strings.HasPrefix(h, prefix) {
            return h[len(prefix):]
        }
    }
    return h
}

func Canonical(scheme, host, port string, stripDefault bool) string {
    h := Lowercase(host)
    if stripDefault {
        if dp, ok := defaultPorts[scheme]; ok && port == dp {
            port = ""
        }
    }
    if port != "" {
        if IsIPv6(h) {
            return "[" + h + "]:" + port
        }
        return h + ":" + port
    }
    return h
}

func IsIPv6(host string) bool {
    return strings.Count(host, ":") >= 2
}

func Compare(a, b string) int {
    ca := Lowercase(a)
    cb := Lowercase(b)
    return strings.Compare(ca, cb)
}

func ValidLabel(label string) bool {
    if label == "" || len(label) > 63 {
        return false
    }
    if label[0] == '-' || label[len(label)-1] == '-' {
        return false
    }
    for _, r := range label {
        if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-') {
            return false
        }
    }
    return true
}

func SplitLabels(host string) []string {
    host = strings.TrimSuffix(Lowercase(host), ".")
    if host == "" {
        return nil
    }
    return strings.Split(host, ".")
}
