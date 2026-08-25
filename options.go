package urlnorm

type Options struct {
    NodeID           string
    LowercaseHost    bool
    SortQuery        bool
    StripDefaultPort bool
    RemoveFragment   bool
    CollapsePath     bool
    AuditPath        string
    MaxCache         int
}

func (o Options) withDefaults() Options {
    if o.NodeID == "" {
        o.NodeID = "local"
    }
    if o.MaxCache <= 0 {
        o.MaxCache = 512
    }
    if !o.LowercaseHost {
        o.LowercaseHost = true
    }
    if !o.SortQuery {
        o.SortQuery = true
    }
    return o
}
