package urlnorm

func (n *Normalizer) Health() Health {
    n.mu.RLock()
    defer n.mu.RUnlock()
    return Health{OK: !n.closed, Closed: n.closed, NodeID: n.opts.NodeID}
}

func (n *Normalizer) Stats() Stats {
    n.mu.RLock()
    defer n.mu.RUnlock()
    return n.stats
}
