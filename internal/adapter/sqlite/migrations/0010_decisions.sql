CREATE TABLE cases (
 id INTEGER PRIMARY KEY,
 graph TEXT NOT NULL, revision INTEGER NOT NULL,
 opened_at INTEGER NOT NULL, entry TEXT NOT NULL, process TEXT NOT NULL, pid INTEGER NOT NULL,
 container TEXT NOT NULL, container_name TEXT NOT NULL, node TEXT NOT NULL, propose TEXT NOT NULL,
 route TEXT NOT NULL, evidence TEXT NOT NULL, also_count INTEGER NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('waiting','sealed')), seal TEXT NOT NULL, sealed_at INTEGER NOT NULL,
 reason_draft TEXT NOT NULL
);
CREATE UNIQUE INDEX cases_one_waiting ON cases(graph,propose,container) WHERE state='waiting';
CREATE INDEX cases_opened ON cases(state,opened_at,id);
CREATE INDEX cases_sealed ON cases(state,sealed_at,id);
CREATE TABLE case_entries (
 case_id INTEGER NOT NULL REFERENCES cases(id), entry TEXT NOT NULL,
 PRIMARY KEY(entry,case_id)
) WITHOUT ROWID;
-- Keep the reverse lookup in the same statement as the ordered evidence.
CREATE TRIGGER case_entries_insert AFTER INSERT ON cases BEGIN
 INSERT INTO case_entries SELECT NEW.id,value FROM json_each(NEW.evidence) GROUP BY value;
END;
CREATE TRIGGER case_entries_update AFTER UPDATE OF evidence ON cases WHEN OLD.evidence != NEW.evidence BEGIN
 DELETE FROM case_entries WHERE case_id=NEW.id;
 INSERT INTO case_entries SELECT NEW.id,value FROM json_each(NEW.evidence) GROUP BY value;
END;
CREATE INDEX case_entries_by_case ON case_entries(case_id);
CREATE TABLE evaluations(
 entry TEXT NOT NULL, graph TEXT NOT NULL, revision INTEGER NOT NULL, at INTEGER NOT NULL,
 outcome TEXT NOT NULL CHECK(outcome IN ('closed','case','error')), case_id INTEGER REFERENCES cases(id), error TEXT NOT NULL,
 PRIMARY KEY(entry, graph)
) WITHOUT ROWID;
CREATE INDEX evaluations_counts ON evaluations(at,outcome);
CREATE TABLE judgments(
 entry TEXT NOT NULL, graph TEXT NOT NULL, step TEXT NOT NULL, revision INTEGER NOT NULL,
 judge TEXT NOT NULL, version TEXT NOT NULL, judged INTEGER NOT NULL, probability REAL NOT NULL,
 answer TEXT NOT NULL, at INTEGER NOT NULL,
 PRIMARY KEY(entry,graph,step), FOREIGN KEY(entry,graph) REFERENCES evaluations(entry,graph)
) WITHOUT ROWID;
CREATE INDEX judgments_answers ON judgments(graph,step,at,answer);
CREATE TABLE evaluation_drops(date TEXT PRIMARY KEY, n INTEGER NOT NULL CHECK(n>=0));

CREATE TABLE explanations (
  case_id INTEGER PRIMARY KEY REFERENCES cases(id),
  state TEXT NOT NULL CHECK(state IN ('writing','ready','declined','failed')),
  explanation TEXT NOT NULL
);
CREATE INDEX explanations_writing ON explanations(case_id) WHERE state='writing';
CREATE TABLE answers (
  id INTEGER PRIMARY KEY, case_id INTEGER NOT NULL REFERENCES cases(id),
  question TEXT NOT NULL, claims TEXT NOT NULL, at INTEGER NOT NULL
);
CREATE INDEX answers_by_case ON answers(case_id, at, id);
CREATE TABLE entry_insights (entry TEXT PRIMARY KEY, explanation TEXT NOT NULL) WITHOUT ROWID;

-- A process insight visits this process's entries in ledger order.
CREATE INDEX entries_process_at ON entries (proc_exec_id, at DESC, id DESC);
