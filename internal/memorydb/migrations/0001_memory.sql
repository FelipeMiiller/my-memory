CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE TABLE documents(
 path text PRIMARY KEY, object_key text NOT NULL UNIQUE, etag text NOT NULL,
 version_id text NOT NULL, content_hash text NOT NULL, size_bytes bigint NOT NULL,
 title text, abstract text, category text NOT NULL DEFAULT 'resource',
 index_status text NOT NULL DEFAULT 'pending', indexed_etag text, embed_epoch text,
 object_mtime timestamptz NOT NULL, original_mtime timestamptz, deleted_at timestamptz,
 index_generation bigint NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now());
CREATE UNIQUE INDEX documents_lower_path_live ON documents(lower(path)) WHERE deleted_at IS NULL;
CREATE INDEX documents_hash ON documents(content_hash);
CREATE TABLE chunks(
 document_path text NOT NULL REFERENCES documents(path) ON DELETE CASCADE,
 chunk_index int NOT NULL, heading_path text, start_byte int NOT NULL, end_byte int NOT NULL,
 start_line int NOT NULL, end_line int NOT NULL, content text NOT NULL, content_hash text NOT NULL,
 embedding vector(384) NOT NULL, embed_epoch text NOT NULL,
 fts tsvector GENERATED ALWAYS AS (to_tsvector('simple',content)) STORED,
 PRIMARY KEY(document_path,chunk_index));
CREATE INDEX chunks_embedding_hnsw ON chunks USING hnsw(embedding vector_cosine_ops);
CREATE INDEX chunks_fts ON chunks USING gin(fts);
CREATE TABLE graph_nodes(id text PRIMARY KEY, type text NOT NULL, name text NOT NULL,
 document_path text REFERENCES documents(path) ON DELETE SET NULL);
CREATE TABLE graph_edges(source_id text NOT NULL REFERENCES graph_nodes(id) ON DELETE CASCADE,
 target_id text NOT NULL REFERENCES graph_nodes(id) ON DELETE CASCADE,
 relation text NOT NULL, weight real NOT NULL DEFAULT 1,
 PRIMARY KEY(source_id,target_id,relation));
CREATE TABLE document_tags(document_path text NOT NULL REFERENCES documents(path) ON DELETE CASCADE,
 tag text NOT NULL, tag_key text NOT NULL,
 resolved_doc_path text REFERENCES documents(path) ON DELETE SET NULL,
 PRIMARY KEY(document_path,tag_key));
CREATE TABLE document_properties(document_path text NOT NULL REFERENCES documents(path) ON DELETE CASCADE,
 key text NOT NULL, value text NOT NULL, value_type text NOT NULL DEFAULT 'string',
 PRIMARY KEY(document_path,key));
CREATE TABLE index_jobs(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 op text NOT NULL, path text NOT NULL, object_key text NOT NULL, etag text, version_id text,
 content_hash text, embed_epoch text NOT NULL, generation bigint NOT NULL,
 status text NOT NULL DEFAULT 'pending', attempts int NOT NULL DEFAULT 0,
 run_after timestamptz NOT NULL DEFAULT now(), locked_by text, claim_token uuid,
 heartbeat_at timestamptz, lease_expires_at timestamptz, last_error text,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now());
CREATE UNIQUE INDEX index_jobs_active ON index_jobs(op,object_key,etag,embed_epoch,generation)
 NULLS NOT DISTINCT WHERE status IN ('pending','running');
CREATE TABLE proposals(id uuid PRIMARY KEY, path text NOT NULL, status text NOT NULL DEFAULT 'pending',
 actor text NOT NULL, base_etag text, proposed_content text NOT NULL, edited_content text,
 final_hash text, applying_since timestamptz, apply_attempts int NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE audit_log(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 actor text NOT NULL, action text NOT NULL, path text, detail jsonb NOT NULL DEFAULT '{}',
 created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE sessions(id_hash text PRIMARY KEY, csrf_hash text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(), expires_at timestamptz NOT NULL, last_seen_at timestamptz);
CREATE TABLE mcp_tokens(id uuid PRIMARY KEY, actor text NOT NULL,
 scope text NOT NULL CHECK(scope IN ('read','propose')), token_hash text NOT NULL UNIQUE,
 token_prefix text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 last_used_at timestamptz, expires_at timestamptz, revoked_at timestamptz);
