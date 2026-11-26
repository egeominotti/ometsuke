-- Find the latest case route recorded for an installed graph revision.
CREATE INDEX cases_by_graph_revision ON cases(graph, revision, opened_at DESC, id DESC);
