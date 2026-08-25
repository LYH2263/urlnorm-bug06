package hostnorm

import (
    "strconv"
    "strings"
)

func NormalizePort(scheme, port string, stripDefault bool) string {
    port = strings.TrimSpace(port)
    if port == "" {
        return ""
    }
    if _, err := strconv.Atoi(port); err != nil {
        return port
    }
    if stripDefault {
        if dp, ok := defaultPorts[strings.ToLower(scheme)]; ok && port == dp {
            return ""
        }
    }
    return port
}

func ParsePort(raw string) (string, bool) {
    if raw == "" {
        return "", false
    }
    n, err := strconv.Atoi(raw)
    if err != nil || n < 0 || n > 65535 {
        return raw, false
    }
    return strconv.Itoa(n), true
}

func DefaultForScheme(scheme string) string {
    if dp, ok := defaultPorts[strings.ToLower(scheme)]; ok {
        return dp
    }
    return ""
}

func EffectivePort(scheme, port string) string {
    if port != "" {
        return port
    }
    return DefaultForScheme(scheme)
}
