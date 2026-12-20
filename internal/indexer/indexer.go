// Package indexer is the indexing worker: it claims index_jobs, reads the
// raw note from MinIO (source), and rewrites the derived Postgres index
// (chunks, tags, properties, graph) in one transaction per note.
// Spec: specs/02-minio-postgres.md §2.5 (claim/lease/fencing) and §3.1
// (chunk/graph contract).
package indexer

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/FelipeMiiller/my-memory/internal/embedder"
	"github.com/FelipeMiiller/my-memory/internal/parser"
)

const (
	chunkTarget   = 1200 // chars, spec 02 §3.1
	chunkCap      = 1800
	chunkOverlap  = 150
	chunkMergeMin = 200
	maxAttempts   = 5
	lease         = 60 * time.Second
	heartbeat     = 20 * time.Second
)

// Objects reads a specific object version from MinIO.
type Objects interface {
	GetObjectVersion(ctx context.Context, key, version string) ([]byte, string, string, error)
}

type Worker struct {
	DB       *sql.DB
	Objects  Objects
	Embedder embedder.Embedder
	ID       string // locked_by; defaults to hostname-pid
	Poll     time.Duration
}

func (w *Worker) id() string {
	if w.ID != "" {
		return w.ID
	}
	host, _ := os.Hostname()
	return fmt.Sprintf("%s-%d", host, os.Getpid())
}

type job struct {
	id          int64
	op          string
	path        string
	objectKey   string
	etag        string
	versionID   string
	contentHash string
	embedEpoch  string
	generation  int64
	attempts    int
	claimToken  string
}

// Run polls until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	poll := w.Poll
	if poll <= 0 {
		poll = 2 * time.Second
	}
	for {
		worked, err := w.ProcessOne(ctx)
		if err != nil && ctx.Err() == nil {
			fmt.Fprintf(os.Stderr, "indexer: %v\n", err)
		}
		if worked && ctx.Err() == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(poll):
		}
	}
}

// ProcessOne claims and processes a single job. worked=false means no job
// was due. A job failure is recorded on the job (backoff/dead) and also
// returned for logging.
func (w *Worker) ProcessOne(ctx context.Context) (bool, error) {
	j, err := w.claim(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	stop := w.heartbeat(ctx, j)
	err = w.process(ctx, j)
	stop()
	if err != nil {
		if ferr := w.fail(ctx, j, err); ferr != nil {
			return true, fmt.Errorf("%w (recording failure: %v)", err, ferr)
		}
		return true, err
	}
	return true, nil
}

func (w *Worker) claim(ctx context.Context) (*job, error) {
	var j job
	err := w.DB.QueryRowContext(ctx, `
		UPDATE index_jobs SET status='running', locked_by=$1,
		  claim_token=gen_random_uuid(), heartbeat_at=now(),
		  lease_expires_at=now()+$2::interval, attempts=attempts+1,
		  updated_at=now()
		WHERE id=(SELECT id FROM index_jobs
		  WHERE (status='pending' AND run_after<=now())
		     OR (status='running' AND lease_expires_at<now())
		  ORDER BY run_after,id FOR UPDATE SKIP LOCKED LIMIT 1)
		RETURNING id,op,path,object_key,coalesce(etag,''),coalesce(version_id,''),
		  coalesce(content_hash,''),embed_epoch,generation,attempts,claim_token::text`,
		w.id(), fmt.Sprintf("%d seconds", int(lease.Seconds()))).
		Scan(&j.id, &j.op, &j.path, &j.objectKey, &j.etag, &j.versionID,
			&j.contentHash, &j.embedEpoch, &j.generation, &j.attempts, &j.claimToken)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (w *Worker) heartbeat(ctx context.Context, j *job) func() {
	done := make(chan struct{})
	go func() {
		t := time.NewTicker(heartbeat)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				_, _ = w.DB.ExecContext(ctx, `
					UPDATE index_jobs SET heartbeat_at=now(),
					  lease_expires_at=now()+$3::interval, updated_at=now()
					WHERE id=$1 AND claim_token=$2::uuid AND status='running'`,
					j.id, j.claimToken, fmt.Sprintf("%d seconds", int(lease.Seconds())))
			}
		}
	}()
	return func() { close(done) }
}

func backoff(attempts int) time.Duration {
	d := time.Duration(1<<min(attempts, 6)) * 5 * time.Second
	if d > 5*time.Minute {
		d = 5 * time.Minute
	}
	return d
}

func (w *Worker) fail(ctx context.Context, j *job, cause error) error {
	msg := cause.Error()
	if len(msg) > 500 {
		msg = msg[:500]
	}
	if j.attempts >= maxAttempts {
		if _, err := w.DB.ExecContext(ctx, `
			UPDATE index_jobs SET status='dead', last_error=$3, locked_by=NULL,
			  claim_token=NULL, lease_expires_at=NULL, updated_at=now()
			WHERE id=$1 AND claim_token=$2::uuid AND status='running'`,
			j.id, j.claimToken, msg); err != nil {
			return err
		}
		_, err := w.DB.ExecContext(ctx, `
			UPDATE documents SET index_status='error', updated_at=now()
			WHERE path=$1 AND index_generation=$2`, j.path, j.generation)
		return err
	}
	_, err := w.DB.ExecContext(ctx, `
		UPDATE index_jobs SET status='pending', last_error=$3, locked_by=NULL,
		  claim_token=NULL, lease_expires_at=NULL,
		  run_after=now()+$4::interval, updated_at=now()
		WHERE id=$1 AND claim_token=$2::uuid AND status='running'`,
		j.id, j.claimToken, msg,
		fmt.Sprintf("%d seconds", int(backoff(j.attempts).Seconds())))
	return err
}

// superseded marks an old-generation job done without touching the index.
func (w *Worker) superseded(ctx context.Context, j *job) error {
	_, err := w.DB.ExecContext(ctx, `
		UPDATE index_jobs SET status='done', locked_by=NULL, claim_token=NULL,
		  lease_expires_at=NULL, updated_at=now()
		WHERE id=$1 AND claim_token=$2::uuid AND status='running'`,
		j.id, j.claimToken)
	return err
}

func (w *Worker) process(ctx context.Context, j *job) error {
	if j.op == "delete" {
		return w.applyDelete(ctx, j)
	}
	if j.op != "upsert" && j.op != "reindex" {
		return fmt.Errorf("unknown index op %q", j.op)
	}
	// Generation guard before paying for fetch/embed.
	var gen int64
	var docETag string
	err := w.DB.QueryRowContext(ctx,
		`SELECT index_generation, etag FROM documents WHERE path=$1`, j.path).
		Scan(&gen, &docETag)
	if errors.Is(err, sql.ErrNoRows) {
		return w.superseded(ctx, j)
	}
	if err != nil {
		return err
	}
	if gen != j.generation {
		return w.superseded(ctx, j)
	}
	content, etag, _, err := w.Objects.GetObjectVersion(ctx, j.objectKey, j.versionID)
	if err != nil {
		return fmt.Errorf("get object: %w", err)
	}
	if j.etag != "" && etag != "" && etag != j.etag {
		return fmt.Errorf("etag mismatch: job %s object %s", j.etag, etag)
	}
	if j.contentHash != "" {
		sum := sha256.Sum256(content)
		if hex.EncodeToString(sum[:]) != j.contentHash {
			return fmt.Errorf("content hash mismatch for %s", j.path)
		}
	}
	note := parseNote(j.path, string(content))
	vectors := make([]string, len(note.chunks))
	for i, c := range note.chunks {
		text := note.title + "\n" + c.headingPath + "\n" + c.content
		vec, err := w.Embedder.GenerateEmbedding(text)
		if err != nil {
			return fmt.Errorf("embed chunk %d: %w", i, err)
		}
		vectors[i], err = vectorLiteral(vec)
		if err != nil {
			return fmt.Errorf("chunk %d: %w", i, err)
		}
	}
	return w.applyUpsert(ctx, j, note, vectors)
}

func (w *Worker) applyUpsert(ctx context.Context, j *job, note *parsedNote, vectors []string) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var gen int64
	if err := tx.QueryRowContext(ctx,
		`SELECT index_generation FROM documents WHERE path=$1 FOR UPDATE`, j.path).
		Scan(&gen); err != nil {
		return err
	}
	if gen != j.generation {
		// A newer write landed while embedding; finish as no-op.
		if _, err := tx.ExecContext(ctx, `
			UPDATE index_jobs SET status='done', locked_by=NULL, claim_token=NULL,
			  lease_expires_at=NULL, updated_at=now()
			WHERE id=$1 AND claim_token=$2::uuid AND status='running'`,
			j.id, j.claimToken); err != nil {
			return err
		}
		return tx.Commit()
	}
	for _, q := range []string{
		`DELETE FROM chunks WHERE document_path=$1`,
		`DELETE FROM document_tags WHERE document_path=$1`,
		`DELETE FROM document_properties WHERE document_path=$1`,
		`DELETE FROM graph_edges WHERE source_id=$1`,
	} {
		if _, err := tx.ExecContext(ctx, q, j.path); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO graph_nodes(id,type,name,document_path) VALUES($1,'document',$2,$1)
		ON CONFLICT(id) DO UPDATE SET type='document',name=EXCLUDED.name,
		  document_path=EXCLUDED.document_path`, j.path, note.title); err != nil {
		return err
	}
	for i, c := range note.chunks {
		sum := sha256.Sum256([]byte(c.content))
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO chunks(document_path,chunk_index,heading_path,start_byte,
			  end_byte,start_line,end_line,content,content_hash,embedding,embed_epoch)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::vector,$11)`,
			j.path, i, nullIfEmpty(c.headingPath), c.startByte, c.endByte,
			c.startLine, c.endLine, c.content, hex.EncodeToString(sum[:]),
			vectors[i], j.embedEpoch); err != nil {
			return err
		}
	}
	for _, tag := range note.tags {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO document_tags(document_path,tag,tag_key) VALUES($1,$2,$3)
			ON CONFLICT DO NOTHING`, j.path, tag.display, tag.key); err != nil {
			return err
		}
		nodeID := "tag:" + tag.key
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO graph_nodes(id,type,name) VALUES($1,'tag',$2)
			ON CONFLICT(id) DO NOTHING`, nodeID, tag.display); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO graph_edges(source_id,target_id,relation,weight)
			VALUES($1,$2,'tag',1) ON CONFLICT DO NOTHING`, j.path, nodeID); err != nil {
			return err
		}
	}
	for _, p := range note.properties {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO document_properties(document_path,key,value,value_type)
			VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`,
			j.path, p.key, p.value, p.valueType); err != nil {
			return err
		}
	}
	for target, count := range note.links {
		nodeID, err := resolveLink(ctx, tx, target)
		if err != nil {
			return err
		}
		if nodeID == j.path {
			continue // self-link
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO graph_edges(source_id,target_id,relation,weight)
			VALUES($1,$2,'wikilink',$3)
			ON CONFLICT(source_id,target_id,relation)
			DO UPDATE SET weight=EXCLUDED.weight`,
			j.path, nodeID, min(count, 10)); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE documents SET title=$2, abstract=$3,
		  category=coalesce(nullif($4,''),category),
		  index_status='indexed', indexed_etag=$5, embed_epoch=$6, updated_at=now()
		WHERE path=$1`, j.path, note.title, nullIfEmpty(note.abstract),
		note.category, j.etag, j.embedEpoch); err != nil {
		return err
	}
	return finishJob(ctx, tx, j)
}

func (w *Worker) applyDelete(ctx context.Context, j *job) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM chunks WHERE document_path=$1`,
		`DELETE FROM document_tags WHERE document_path=$1`,
		`DELETE FROM document_properties WHERE document_path=$1`,
		`DELETE FROM graph_edges WHERE source_id=$1`,
		// Tombstone stays a stub target for whoever links to it (spec §3.1).
		`UPDATE graph_nodes SET type='stub', document_path=NULL WHERE id=$1`,
		`UPDATE documents SET deleted_at=coalesce(deleted_at,now()),
		   index_status='indexed', indexed_etag=NULL, updated_at=now()
		 WHERE path=$1 AND index_generation=$2`,
	} {
		args := []any{j.path}
		if strings.Contains(q, "$2") {
			args = append(args, j.generation)
		}
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return err
		}
	}
	return finishJob(ctx, tx, j)
}

// finishJob completes the job with claim fencing; a lost claim rolls back.
func finishJob(ctx context.Context, tx *sql.Tx, j *job) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE index_jobs SET status='done', last_error=NULL, locked_by=NULL,
		  claim_token=NULL, lease_expires_at=NULL, updated_at=now()
		WHERE id=$1 AND claim_token=$2::uuid AND status='running'`,
		j.id, j.claimToken)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("claim lost for job %d", j.id)
	}
	return tx.Commit()
}

// resolveLink maps a wikilink target to a graph node id, creating a stub
// when it does not resolve to exactly one live document (spec §3.1).
func resolveLink(ctx context.Context, tx *sql.Tx, target string) (string, error) {
	withExt := target
	if !strings.HasSuffix(withExt, ".md") {
		withExt += ".md"
	}
	var found []string
	rows, err := tx.QueryContext(ctx, `
		SELECT path FROM documents WHERE deleted_at IS NULL AND (
		  path=$1 OR path=$2
		  OR right(path,length($3))=$3 OR right(path,length($4))=$4)
		LIMIT 3`, target, withExt, "/"+target, "/"+withExt)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return "", err
		}
		found = append(found, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	if len(found) != 1 {
		// Unique title as last resort.
		found = found[:0]
		rows, err := tx.QueryContext(ctx, `
			SELECT path FROM documents WHERE deleted_at IS NULL
			  AND lower(title)=lower($1) LIMIT 2`, target)
		if err != nil {
			return "", err
		}
		for rows.Next() {
			var p string
			if err := rows.Scan(&p); err != nil {
				rows.Close()
				return "", err
			}
			found = append(found, p)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return "", err
		}
	}
	if len(found) == 1 {
		var title sql.NullString
		_ = tx.QueryRowContext(ctx,
			`SELECT title FROM documents WHERE path=$1`, found[0]).Scan(&title)
		name := title.String
		if name == "" {
			name = strings.TrimSuffix(path.Base(found[0]), ".md")
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO graph_nodes(id,type,name,document_path)
			VALUES($1,'document',$2,$1)
			ON CONFLICT(id) DO UPDATE SET type='document',
			  document_path=EXCLUDED.document_path`, found[0], name); err != nil {
			return "", err
		}
		return found[0], nil
	}
	stubID := "stub:" + strings.ToLower(target)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO graph_nodes(id,type,name) VALUES($1,'stub',$2)
		ON CONFLICT(id) DO NOTHING`, stubID, target); err != nil {
		return "", err
	}
	return stubID, nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// vectorLiteral validates (dim, finite, non-zero) and L2-normalizes.
func vectorLiteral(vec []float32) (string, error) {
	if len(vec) != embedder.EmbeddingDim {
		return "", fmt.Errorf("embedding dim %d, want %d", len(vec), embedder.EmbeddingDim)
	}
	var norm float64
	for _, v := range vec {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return "", fmt.Errorf("embedding has non-finite component")
		}
		norm += float64(v) * float64(v)
	}
	norm = math.Sqrt(norm)
	if norm == 0 {
		return "", fmt.Errorf("embedding is zero vector")
	}
	parts := make([]string, len(vec))
	for i, v := range vec {
		parts[i] = strconv.FormatFloat(float64(v)/norm, 'g', -1, 64)
	}
	return "[" + strings.Join(parts, ",") + "]", nil
}

// --- parsing / chunking ---

type chunk struct {
	headingPath        string
	startByte, endByte int
	startLine, endLine int
	content            string
}

type tagRef struct{ display, key string }
type property struct{ key, value, valueType string }

type parsedNote struct {
	title, abstract, category string
	tags                      []tagRef
	properties                []property
	links                     map[string]int
	chunks                    []chunk
}

var headingRe = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)

func parseNote(notePath, content string) *parsedNote {
	fm, body := parser.ExtractFrontmatter(content)
	bodyOffset := 0
	if fm != nil && strings.HasSuffix(content, body) {
		bodyOffset = len(content) - len(body)
	} else {
		body = content
	}
	note := &parsedNote{links: map[string]int{}}
	if fm != nil {
		note.title = fm.Title
		note.abstract = fm.Abstract
		if note.abstract == "" {
			note.abstract = fm.Summary
		}
		note.category = fm.Category
		for k, v := range fm.Properties {
			note.properties = append(note.properties, makeProperty(k, v))
		}
	}
	note.chunks = chunkBody(body, bodyOffset, strings.Count(content[:bodyOffset], "\n"))
	if note.title == "" {
		for _, line := range strings.Split(body, "\n") {
			if m := headingRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil && len(m[1]) == 1 {
				note.title = m[2]
				break
			}
		}
	}
	if note.title == "" {
		note.title = strings.TrimSuffix(path.Base(notePath), ".md")
	}
	if note.abstract == "" {
		note.abstract = parser.ExtractMicroAbstract(body, 280)
	}
	conn := parser.ExtractConnections(content)
	seenTag := map[string]bool{}
	for _, t := range conn.Tags {
		key, ok := parser.NormalizeTag(t)
		if !ok || seenTag[key] {
			continue
		}
		seenTag[key] = true
		note.tags = append(note.tags, tagRef{display: t, key: key})
	}
	for _, l := range conn.Links {
		if l.IsSameDoc || l.Target == "" || l.IsFederated {
			continue
		}
		note.links[l.Target]++
	}
	return note
}

func makeProperty(key string, v any) property {
	switch val := v.(type) {
	case string:
		return property{key, val, "string"}
	case bool:
		return property{key, strconv.FormatBool(val), "bool"}
	case int:
		return property{key, strconv.Itoa(val), "number"}
	case float64:
		return property{key, strconv.FormatFloat(val, 'g', -1, 64), "number"}
	default:
		b, _ := json.Marshal(val)
		kind := "object"
		if _, isList := val.([]any); isList {
			kind = "list"
		}
		return property{key, string(b), kind}
	}
}

type block struct {
	headingPath        string
	startByte, endByte int
	startLine, endLine int
	text               string
}

// chunkBody slices by heading, then paragraph blocks; merges small blocks
// under the same heading and splits blocks over the cap (spec §3.1).
func chunkBody(body string, byteOffset, lineOffset int) []chunk {
	var blocks []block
	var headings []string // index = level-1
	var cur []string
	curStart, curLine := 0, 0
	offset, lineNo := byteOffset, lineOffset
	inFence := false
	flush := func(endByte, endLine int) {
		text := strings.TrimRight(strings.Join(cur, "\n"), " \t\r\n")
		if strings.TrimSpace(text) != "" {
			blocks = append(blocks, block{
				headingPath: strings.Join(nonEmpty(headings), " > "),
				startByte:   curStart, endByte: endByte,
				startLine: curLine, endLine: endLine, text: text,
			})
		}
		cur = nil
	}
	for _, raw := range strings.SplitAfter(body, "\n") {
		line := strings.TrimRight(raw, "\r\n")
		lineNo++
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
		}
		if !inFence {
			if m := headingRe.FindStringSubmatch(line); m != nil {
				flush(offset, lineNo-1)
				level := len(m[1])
				for len(headings) < level {
					headings = append(headings, "")
				}
				headings = headings[:level]
				headings[level-1] = m[2]
				offset += len(raw)
				continue
			}
			if trimmed == "" {
				flush(offset, lineNo-1)
				offset += len(raw)
				continue
			}
		}
		if len(cur) == 0 {
			curStart, curLine = offset, lineNo
		}
		cur = append(cur, line)
		offset += len(raw)
	}
	flush(offset, lineNo)

	// Merge neighbours under the same heading up to the target size.
	var merged []block
	for _, b := range blocks {
		if n := len(merged); n > 0 && merged[n-1].headingPath == b.headingPath &&
			(utf8.RuneCountInString(merged[n-1].text)+1+utf8.RuneCountInString(b.text) <= chunkTarget ||
				utf8.RuneCountInString(merged[n-1].text) < chunkMergeMin) &&
			utf8.RuneCountInString(merged[n-1].text)+1+utf8.RuneCountInString(b.text) <= chunkCap {
			merged[n-1].text += "\n" + b.text
			merged[n-1].endByte, merged[n-1].endLine = b.endByte, b.endLine
			continue
		}
		merged = append(merged, b)
	}
	var chunks []chunk
	for _, b := range merged {
		for _, part := range splitBlock(b.text) {
			chunks = append(chunks, chunk{
				headingPath: b.headingPath, startByte: b.startByte,
				endByte: b.endByte, startLine: b.startLine, endLine: b.endLine,
				content: part,
			})
		}
	}
	return chunks
}

func nonEmpty(in []string) []string {
	var out []string
	for _, s := range in {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// splitBlock splits an over-cap block by line; a single over-cap line is
// windowed with overlap.
func splitBlock(text string) []string {
	if utf8.RuneCountInString(text) <= chunkCap {
		return []string{text}
	}
	var parts []string
	var cur []string
	curLen := 0
	flush := func() {
		if len(cur) > 0 {
			parts = append(parts, strings.Join(cur, "\n"))
			cur, curLen = nil, 0
		}
	}
	for _, line := range strings.Split(text, "\n") {
		lineLen := utf8.RuneCountInString(line)
		if lineLen > chunkCap {
			flush()
			runes := []rune(line)
			for start := 0; start < len(runes); {
				end := min(start+chunkCap, len(runes))
				parts = append(parts, string(runes[start:end]))
				if end == len(runes) {
					break
				}
				start = end - chunkOverlap
			}
			continue
		}
		if curLen > 0 && curLen+1+lineLen > chunkCap {
			flush()
		}
		cur = append(cur, line)
		curLen += lineLen + 1
	}
	flush()
	return parts
}
