package sm

type Phase int

const (
    PhaseRaw Phase = iota
    PhaseParsed
    PhaseHostNorm
    PhaseQuerySorted
    PhaseValidated
    PhaseCanonical
)

func (p Phase) String() string {
    switch p {
    case PhaseRaw:
        return "raw"
    case PhaseParsed:
        return "parsed"
    case PhaseHostNorm:
        return "host_norm"
    case PhaseQuerySorted:
        return "query_sorted"
    case PhaseValidated:
        return "validated"
    case PhaseCanonical:
        return "canonical"
    default:
        return "unknown"
    }
}

type Context struct {
    Raw       string
    Scheme    string
    Host      string
    Port      string
    Path      string
    Query     map[string]string
    QueryEnc  string
    Fragment  string
    Phase     Phase
    Canonical string
}

func NewContext(raw string) *Context {
    return &Context{Raw: raw, Phase: PhaseRaw, Query: map[string]string{}}
}

func (c *Context) Advance(to Phase) {
    if to > c.Phase {
        c.Phase = to
    }
}
