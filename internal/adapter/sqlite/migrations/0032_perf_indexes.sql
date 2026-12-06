-- Optimize per-node policy lookups and per-graph evaluation reading queries.
CREATE INDEX IF NOT EXISTS fleet_policies_node_id
    ON fleet_policies(node_id, name);

CREATE INDEX IF NOT EXISTS evaluations_graph_rev_at
    ON evaluations(graph, revision, at);
