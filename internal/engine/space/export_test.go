package space

// SummaryCount is how many chunks the graph has summarized.
func SummaryCount(g *ChunkGraph) int { return len(g.summaries) }
