-- Index entries by host node for fleet node filtering without temporary B-trees.
CREATE INDEX IF NOT EXISTS entries_node_at_id ON entries(node, at DESC, id DESC) WHERE node <> '';
