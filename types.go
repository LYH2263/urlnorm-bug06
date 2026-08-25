package urlnorm

import "time"

type ParsedURL struct {
    Scheme   string
    Host     string
    Port     string
    Path     string
    RawQuery string
    Query    map[string]string
    Fragment string
    User     string
}

type NormalizedURL struct {
    Canonical string
    Scheme    string
    Host      string
    Path      string
    Query     string
    Fragment  string
}

type CompareResult struct {
    Equal       bool
    HostMatch   bool
    ResourceMatch bool
    Left        string
    Right       string
}

type Stats struct {
    NormalizedTotal int64
    CompareTotal    int64
    CacheHits       int64
}

type Health struct {
    OK     bool
    Closed bool
    NodeID string
}

type AuditEntry struct {
    Raw        string
    Canonical  string
    SameResource bool
    At         time.Time
}
