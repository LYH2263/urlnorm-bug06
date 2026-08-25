package querysort

import (
    "net/url"
    "strings"
)

func DecodeComponent(s string) (string, error) {
    return url.QueryUnescape(s)
}

func EncodeComponent(s string) string {
    return url.QueryEscape(s)
}

func NormalizePlus(raw string) string {
    return strings.ReplaceAll(raw, "+", " ")
}

func StripTracking(kv map[string]string, prefixes []string) map[string]string {
    out := CopyMap(kv)
    for k := range out {
        for _, p := range prefixes {
            if strings.HasPrefix(k, p) {
                delete(out, k)
            }
        }
    }
    return out
}

func Merge(a, b map[string]string) map[string]string {
    out := CopyMap(a)
    for k, v := range b {
        out[k] = v
    }
    return out
}

func FirstValue(raw, key string) (string, bool) {
    kv, err := ParseQuery(raw)
    if err != nil {
        return "", false
    }
    v, ok := kv[key]
    return v, ok
}
