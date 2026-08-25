package validate

import (
    "fmt"
    "strings"
)

type URLInput struct {
    Scheme string
    Host   string
    Path   string
}

var allowedSchemes = map[string]bool{
    "http": true, "https": true, "ws": true, "wss": true, "ftp": true,
}

func URL(in URLInput) error {
    if in.Scheme != "" && !allowedSchemes[strings.ToLower(in.Scheme)] {
        return fmt.Errorf("validate: unsupported scheme %q", in.Scheme)
    }
    if in.Host == "" && !strings.HasPrefix(in.Path, "/") && in.Path != "" {
        return fmt.Errorf("validate: host required for non-relative path")
    }
    if strings.ContainsAny(in.Host, " \t\n\r") {
        return fmt.Errorf("validate: illegal host")
    }
    return nil
}

func Raw(raw string) error {
    if strings.TrimSpace(raw) == "" {
        return fmt.Errorf("validate: empty url")
    }
    if strings.Contains(raw, "\x00") {
        return fmt.Errorf("validate: null byte")
    }
    return nil
}

func Host(host string) error {
    if host == "" {
        return fmt.Errorf("validate: empty host")
    }
    if strings.Contains(host, "..") {
        return fmt.Errorf("validate: suspicious host")
    }
    return nil
}

func QueryKey(key string) error {
    if key == "" {
        return fmt.Errorf("validate: empty query key")
    }
    if strings.ContainsAny(key, "&= ") {
        return fmt.Errorf("validate: illegal query key")
    }
    return nil
}
