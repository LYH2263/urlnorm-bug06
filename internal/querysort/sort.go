package querysort

import (
    "net/url"
    "sort"
    "strings"
)

func ParseQuery(raw string) (map[string]string, error) {
    if raw == "" {
        return map[string]string{}, nil
    }
    vals, err := url.ParseQuery(raw)
    if err != nil {
        return nil, err
    }
    out := make(map[string]string, len(vals))
    for k, vs := range vals {
        if len(vs) == 0 {
            out[k] = ""
        } else {
            out[k] = vs[len(vs)-1]
        }
    }
    return out, nil
}

func SortKeys(kv map[string]string) []string {
    keys := make([]string, 0, len(kv))
    for k := range kv {
        keys = append(keys, k)
    }
    sort.Strings(keys)
    return keys
}

func EncodeSorted(kv map[string]string) string {
    if len(kv) == 0 {
        return ""
    }
    keys := SortKeys(kv)
    var parts []string
    for _, k := range keys {
        v := kv[k]
        if v == "" {
            parts = append(parts, url.QueryEscape(k))
        } else {
            parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
        }
    }
    return strings.Join(parts, "&")
}

func CopyMap(src map[string]string) map[string]string {
    if src == nil {
        return map[string]string{}
    }
    out := make(map[string]string, len(src))
    for k, v := range src {
        out[k] = v
    }
    return out
}

func Equal(a, b map[string]string) bool {
    if len(a) != len(b) {
        return false
    }
    for k, va := range a {
        vb, ok := b[k]
        if !ok || va != vb {
            return false
        }
    }
    return true
}
