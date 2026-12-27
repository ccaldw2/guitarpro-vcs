CREATE TABLE IF NOT EXISTS scores (
   blob_sha256 TEXT PRIMARY KEY,
   xml_sha256 TEXT NOT NULL,
   gp_rel_path TEXT NOT NULL,
   xml_rel_path TEXT NOT NULL,
   gp_bytes INTEGER NOT NULL,
   xml_bytes INTEGER NOT NULL,
   score_json TEXT NOT NULL,
   created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS revisions (
   id TEXT PRIMARY KEY,
   blob_sha256 TEXT NOT NULL REFERENCES scores(blob_sha256),
   parent_id TEXT REFERENCES revisions(id),
   message TEXT NOT NULL DEFAULT '',
   author TEXT NOT NULL DEFAULT '',
   created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS branches (
   name TEXT PRIMARY KEY,
   head_revision_id TEXT NOT NULL REFERENCES revisions(id),
   updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_scores_xml_sha ON scores(xml_sha256);
CREATE INDEX IF NOT EXISTS idx_revisions_parent ON revisions(parent_id);
CREATE INDEX IF NOT EXISTS idx_revisions_blob ON revisions(blob_sha256);