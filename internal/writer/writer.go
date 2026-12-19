package writer

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/FelipeMiiller/my-memory/internal/event_runtime"
	"github.com/FelipeMiiller/my-memory/internal/policy"
)

// MaxWriteBytes is the hard size limit for a single .md write (ADR-044
// §Edge Cases — markdown typical is < 100 KiB; this covers `![[file]]`
// embeds). Writers exceeding this limit are rejected up-front with
// ErrWriteFailed, before any disk or database work happens.
const MaxWriteBytes = 5 << 20 // 5 MiB

// WarnWriteBytes is the size above which the writer emits a warning
// event payload field. Warnings are informational — they do not fail
// the write — but they surface to the audit subscriber so operators can
// flag unusually large writes.
const WarnWriteBytes = 1 << 20 // 1 MiB

// Writer is the single ingress point for vault mutations (ADR-044). It
// guarantees that a successful Write commits the `.md` file to disk and
// the corresponding `memory.committed` envelope to the event_log in the
// same SQLite WAL transaction. On any failure between the .md write and
// the COMMIT, the .md file is removed as a compensating action so the
// filesystem and the database cannot diverge.
//
// The Writer does NOT hold the .md file open or stream its contents.
// Atomicity comes from the standard `tmp + rename` pattern documented
// in the spec; the rename is atomic on POSIX and on Windows when using
// os.Rename (Go runtime handles MoveFileEx with replace-existing flag).
type Writer struct {
	db  *sql.DB
	log *event_runtime.Log
}

// New constructs a Writer bound to the given database handle and event
// log. Both must be initialized (event_log and projection_cursor tables
// must exist — see internal/db.Schema and the event-runtime-event-log
// spec).
func New(db *sql.DB, log *event_runtime.Log) *Writer {
	return &Writer{db: db, log: log}
}

// WriteRequest captures everything the writer needs to perform a single
// vault mutation. The fields are explicit (rather than variadic) so the
// caller cannot accidentally omit a required value.
type WriteRequest struct {
	// DocumentID is the vault document id. When empty, the writer
	// derives it from Path via filepath-to-id hashing so the caller
	// can write a new document without first generating an id.
	DocumentID string

	// Path is the on-disk location of the .md file. Must be absolute
	// (relative paths would make the precondition check racy across
	// the cwd of concurrent processes).
	Path string

	// RelativePath is the repository-relative POSIX path (e.g.
	// "concepts/auth.md") persisted in documents.path and
	// committedPayload.relative_path so the index stays portable
	// across machines. When empty, falls back to DocumentID if it is
	// not an OS-absolute path, else Path.
	RelativePath string

	// Content is the new markdown body. Replaces any existing content
	// at Path atomically (the writer does not merge with the existing
	// file — that is the caller's responsibility via a read-modify-write
	// loop guarded by ExpectedRevision).
	Content []byte

	// Actor identifies who is performing the write. ADR-050 §DR-3
	// mandates this for audit; common values are "user:<owner>",
	// "agent:<model>", or "system:<component>".
	Actor string

	// CorrelationID propagates the upstream turn or tool-call id into
	// the emitted envelope, so replay traces the full causal chain.
	CorrelationID string

	// CausationID points to the immediate parent event (optional).
	CausationID string

	// ExpectedRevision enforces the precondition check (ADR-044 §P3).
	// When nil, the write proceeds unconditionally — this preserves
	// backward compatibility with status-quo callers (mem note create
	// from CLI without --if-match).
	//
	// Pointer-to-int64 is used (rather than int64 + a sentinel value)
	// so "no precondition" is unambiguous in the type signature.
	ExpectedRevision *int64

	// Provenance is optional audit metadata that flows into the
	// emitted envelope. ADR-050 §LLM04 mandates this for any content
	// imported from outside the vault (quarantine decisions, trust
	// levels, etc.).
	Provenance *event_runtime.Provenance

	// PolicyEngine is an optional ADR-050 gate. When non-nil, the
	// writer calls Decide(actor, path, write) before the transaction
	// begins:
	//   - Allow            → proceeds normally
	//   - RequireApproval  → emits approval.requested event +
	//                        returns ErrApprovalRequired (caller must
	//                        obtain approval out-of-band and retry)
	//   - Deny             → returns ErrPolicyDenied (no event)
	//
	// When nil, the writer skips policy entirely (backward-compat
	// path — T9/T10 are opt-in).
	PolicyEngine *policy.Engine
}

// WriteResult is what a successful Write returns. Callers use this for
// the ACK back to the user/MCP tool.
type WriteResult struct {
	// EventID is the UUID v7 of the memory.committed envelope.
	EventID string
	// Sequence is the event_log.sequence value assigned to the commit.
	Sequence int64
	// Revision is the new documents.revision value (always > previous).
	Revision int64
	// ContentHash is the SHA-256 hex of the .md content (ADR-010).
	ContentHash string
	// Path is the filesystem path that was written to (echoed for
	// caller convenience; equal to req.Path).
	Path string
	// SizeBytes is len(req.Content), captured for the audit payload.
	SizeBytes int
	// OversizeWarning is true when Content > WarnWriteBytes. The write
	// itself succeeds; this flag exists so the audit subscriber can
	// surface a warning event without parsing the payload itself.
	OversizeWarning bool
}

// committedPayload is the JSON body of the memory.committed envelope.
// Stable field order is part of the wire contract — reordering fields
// would break subscribers that pattern-match on position.
//
// IfMatch carries the HTTP-style metadata header "If-Match:
// revision=N" so future HTTP transports (ADR-021 MCP HTTP/SSE) can
// reconstruct precondition semantics from the envelope alone. The
// pointer-to-int64 matches the WriteRequest.ExpectedRevision shape
// (nil = no precondition was requested).
//
// PolicyDecisionID is the stringified Decision (allow /
// require_approval / deny) the policy engine returned for THIS write.
// Empty when no policy engine was supplied (backward-compat path).
// Audit subscribers can correlate the decision back to the YAML
// rule that produced it.
type committedPayload struct {
	Path             string   `json:"path"`
	RelativePath     string   `json:"relative_path,omitempty"`
	ContentHash      string   `json:"content_hash"`
	SizeBytes        int      `json:"size_bytes"`
	Anchors          []string `json:"anchors"`
	Oversize         bool     `json:"oversize,omitempty"`
	IfMatch          *int64   `json:"if_match,omitempty"`
	PolicyDecisionID string   `json:"policy_decision_id,omitempty"`
}

// Write performs the atomic commit described in ADR-044 §P1 AC 1. The
// call flow is:
//
//  1. validate inputs (fail fast before any disk or DB work)
//  2. compute content_hash
//  3. check precondition (if ExpectedRevision is set)
//  4. BEGIN IMMEDIATE
//  5. write .md atomically (tmp + os.Rename)
//  6. INSERT memory.committed envelope via event_runtime.Log.Append
//  7. UPSERT documents row (revision = expected+1, last_event_id, content_hash)
//  8. COMMIT
//
// On any failure between step 5 and step 8, the .md file is removed as
// a compensating action so the filesystem and the database cannot
// diverge. Step 3 (precondition failure) is reported via
// *PreconditionError, a conflict.detected event is emitted for
// forensics, and disk is NOT touched.
// preparedWrite carrega o resultado das etapas de preparação de uma escrita
// (validação, política, hash e precondição) — o que `Write` e `WriteBatch`
// compartilham antes de abrir a transação.
type preparedWrite struct {
	req            WriteRequest
	docID          string
	dbPath         string
	contentHash    string
	newRev         int64
	policyDecision policy.Decision
}

// prepareWrite executa as etapas 1 a 3 do fluxo de escrita (validação,
// consulta do documento existente, gate de política, hash e precondição).
//
// Elas acontecem ANTES da transação porque são todas fail-fast: um erro aqui
// não toca o disco nem o event log (ADR-044 §P1 AC 1).
func (w *Writer) prepareWrite(ctx context.Context, req WriteRequest) (*preparedWrite, error) {
	// --- 1. validate ---
	if req.Path == "" {
		return nil, fmt.Errorf("%w: path is empty", ErrWriteFailed)
	}
	if !filepath.IsAbs(req.Path) {
		return nil, fmt.Errorf("%w: path must be absolute (got %q)", ErrWriteFailed, req.Path)
	}
	if len(req.Content) == 0 {
		return nil, fmt.Errorf("%w: content is empty", ErrWriteFailed)
	}
	if len(req.Content) > MaxWriteBytes {
		return nil, fmt.Errorf("%w: content size %d exceeds hard limit %d MiB",
			ErrWriteFailed, len(req.Content), MaxWriteBytes/(1<<20))
	}

	dbPath := resolveDBPath(req.RelativePath, req.DocumentID, req.Path)

	docID := req.DocumentID
	if docID == "" {
		docID = pathToDocID(req.Path)
	} else if !isOSAbs(docID) {
		if norm := normalizePOSIXRel(docID); norm != "" {
			docID = norm
		}
	}
	var existingID string
	if err := w.db.QueryRowContext(ctx, `SELECT id FROM documents WHERE id = ? OR path = ? LIMIT 1`, docID, dbPath).Scan(&existingID); err == nil && existingID != "" {
		docID = existingID
	}

	// --- 1.5 policy check (ADR-050 §DR-3) ---
	// When a PolicyEngine is supplied, we evaluate the write BEFORE
	// the transaction. Deny → no event, no tx. RequireApproval →
	// emit approval.requested + return ErrApprovalRequired; the
	// caller must obtain approval out-of-band and retry.
	//
	// policyDecisionID is "" when no engine is configured (backward-
	// compat path) — empty string would otherwise be JSON-marshaled
	// with omitempty (omitted) but the field-level decision logic is
	// clearer this way: zero-value Decision is a sentinel meaning
	// "no policy configured".
	var policyDecision policy.Decision
	if req.PolicyEngine != nil {
		policyDecision = req.PolicyEngine.Decide(req.Actor, req.Path, policy.OpWrite)
		switch policyDecision {
		case policy.Deny:
			return nil, fmt.Errorf("%w: actor=%s path=%s", ErrPolicyDenied, req.Actor, req.Path)
		case policy.RequireApproval:
			// Best-effort: emit the request so operators can see
			// what was held back. The caller gets the structured
			// error and decides what to do (poll for approval,
			// queue for human review, etc.).
			w.emitApprovalRequested(ctx, docID, req, policyDecision)
			return nil, fmt.Errorf("%w: actor=%s path=%s", ErrApprovalRequired, req.Actor, req.Path)
		case policy.Allow:
			// fall through — committed payload will carry
			// PolicyDecisionID = "allow" so audit can correlate.
		}
	}

	// --- 2. compute content_hash ---
	sum := sha256.Sum256(req.Content)
	contentHash := hex.EncodeToString(sum[:])

	// --- 3. precondition check ---
	var newRev int64
	if req.ExpectedRevision != nil {
		expected := *req.ExpectedRevision
		if err := Check(ctx, w.db, docID, expected); err != nil {
			// ADR-044 §P4: emit conflict.detected for forensics
			// BEFORE returning the error. Done in a fresh tx so
			// the event is durable independently of the failed
			// write — operators can correlate the attempt with
			// the rejection later.
			w.emitConflictDetected(ctx, docID, req, expected, err)
			return nil, err
		}
		newRev = expected + 1
	} else {
		var currentRev int64
		_ = w.db.QueryRowContext(ctx, `SELECT revision FROM documents WHERE id = ? OR path = ? LIMIT 1`, docID, dbPath).Scan(&currentRev)
		newRev = currentRev + 1
	}

	return &preparedWrite{
		req:            req,
		docID:          docID,
		dbPath:         dbPath,
		contentHash:    contentHash,
		newRev:         newRev,
		policyDecision: policyDecision,
	}, nil
}

// commitInTx executa as etapas 5 a 7 do fluxo de escrita dentro da
// transação do chamador: grava o arquivo, emite o envelope `memory.committed`
// e faz o UPSERT da linha em `documents`.
//
// Em qualquer falha, o arquivo gravado é removido (ação compensadora) para
// que o sistema de arquivos e o banco não diverjam.
func (w *Writer) commitInTx(ctx context.Context, tx *sql.Tx, p *preparedWrite) (WriteResult, error) {
	req := p.req

	// --- 5. write .md atomically ---
	if err := writeMarkdownAtomic(req.Path, req.Content); err != nil {
		return WriteResult{}, fmt.Errorf("%w: %v", ErrWriteFailed, err)
	}

	// If any subsequent step fails, remove the .md we just wrote so
	// filesystem and database cannot diverge. This is the compensating
	// action documented in ADR-044 §Decision Outcome.
	compensate := func() { _ = os.Remove(req.Path) }

	// --- 6. emit memory.committed envelope ---
	committedEnv := event_runtime.NewEnvelope("memory.committed", p.docID)
	committedEnv.Actor = req.Actor
	committedEnv.CorrelationID = req.CorrelationID
	committedEnv.CausationID = req.CausationID
	committedEnv.Revision = int(p.newRev)
	// Only stamp policy_decision_id when a policy engine was actually
	// consulted. Empty string would otherwise be JSON-marshaled
	// with omitempty (omitted) but the field-level decision logic is
	// clearer this way: zero-value Decision is a sentinel meaning
	// "no policy configured".
	policyDecisionID := ""
	if req.PolicyEngine != nil {
		policyDecisionID = p.policyDecision.String()
	}
	payloadRelPath := ""
	if !isOSAbs(p.dbPath) {
		payloadRelPath = p.dbPath
	}
	committedEnv.Payload, _ = json.Marshal(committedPayload{
		Path:             req.Path,
		RelativePath:     payloadRelPath,
		ContentHash:      p.contentHash,
		SizeBytes:        len(req.Content),
		Anchors:          extractWikilinks(req.Content),
		Oversize:         len(req.Content) > WarnWriteBytes,
		IfMatch:          req.ExpectedRevision,
		PolicyDecisionID: policyDecisionID,
	})
	committedEnv.Provenance = req.Provenance

	if err := w.log.Append(ctx, tx, committedEnv); err != nil {
		compensate()
		// ErrDuplicateEventID is a near-impossible race (UUID v7
		// collision); surface as ErrDatabaseUnavailable so callers
		// retry rather than treating it as success.
		if errors.Is(err, event_runtime.ErrDuplicateEventID) {
			return WriteResult{}, fmt.Errorf("%w: %v", ErrDatabaseUnavailable, err)
		}
		return WriteResult{}, fmt.Errorf("%w: append event: %v", ErrDatabaseUnavailable, err)
	}

	// --- 7. UPSERT documents row ---
	newRev := int64(committedEnv.Revision)
	now := time.Now().Unix()
	_, err := tx.ExecContext(ctx, `
		INSERT INTO documents (id, path, revision, last_event_id, updated_at, content_hash)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			path         = excluded.path,
			revision     = excluded.revision,
			last_event_id= excluded.last_event_id,
			updated_at   = excluded.updated_at,
			content_hash = excluded.content_hash
	`, p.docID, p.dbPath, newRev, committedEnv.EventID, now, p.contentHash)
	if err != nil {
		compensate()
		return WriteResult{}, fmt.Errorf("%w: upsert document: %v", ErrDatabaseUnavailable, err)
	}

	return WriteResult{
		EventID:         committedEnv.EventID,
		Sequence:        committedEnv.Sequence,
		Revision:        newRev,
		ContentHash:     p.contentHash,
		Path:            req.Path,
		SizeBytes:       len(req.Content),
		OversizeWarning: len(req.Content) > WarnWriteBytes,
	}, nil
}

// WriteBatch grava N arquivos do vault em UMA única transação
// (ADR-076 D-6 — importação em lote pelo caminho sancionado).
//
// A atomicidade é a mesma do `Write` individual, mas estendida ao lote
// inteiro: ou os N arquivos são gravados e os N envelopes `memory.committed`
// entram no event log, ou nada é gravado. Na falha, todos os arquivos
// escritos pelo lote são removidos (ação compensadora) e a transação é
// revertida.
//
// A preparação de todas as escritas acontece ANTES de abrir a transação:
// um erro de validação, política ou precondição em qualquer item aborta o
// lote inteiro sem tocar o disco.
func (w *Writer) WriteBatch(ctx context.Context, reqs []WriteRequest) ([]WriteResult, error) {
	if len(reqs) == 0 {
		return nil, fmt.Errorf("%w: no requests", ErrWriteFailed)
	}

	prepared := make([]*preparedWrite, 0, len(reqs))
	for _, req := range reqs {
		p, err := w.prepareWrite(ctx, req)
		if err != nil {
			return nil, err
		}
		prepared = append(prepared, p)
	}

	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("%w: begin tx: %v", ErrDatabaseUnavailable, err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	results := make([]WriteResult, 0, len(prepared))
	written := make([]string, 0, len(prepared))
	rollbackFiles := func() {
		for _, path := range written {
			_ = os.Remove(path)
		}
	}

	for _, p := range prepared {
		res, err := w.commitInTx(ctx, tx, p)
		if err != nil {
			rollbackFiles()
			return nil, err
		}
		written = append(written, p.req.Path)
		results = append(results, res)
	}

	if err := tx.Commit(); err != nil {
		rollbackFiles()
		return nil, fmt.Errorf("%w: commit: %v", ErrDatabaseUnavailable, err)
	}
	committed = true

	return results, nil
}

func (w *Writer) Write(ctx context.Context, req WriteRequest) (WriteResult, error) {
	prepared, err := w.prepareWrite(ctx, req)
	if err != nil {
		return WriteResult{}, err
	}

	// --- 4. BEGIN IMMEDIATE ---
	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return WriteResult{}, fmt.Errorf("%w: begin tx: %v", ErrDatabaseUnavailable, err)
	}
	// rollback is a no-op after Commit; safe to defer unconditionally.
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	res, err := w.commitInTx(ctx, tx, prepared)
	if err != nil {
		return WriteResult{}, err
	}

	// --- 8. COMMIT ---
	if err := tx.Commit(); err != nil {
		_ = os.Remove(prepared.req.Path)
		return WriteResult{}, fmt.Errorf("%w: commit: %v", ErrDatabaseUnavailable, err)
	}
	committed = true

	return res, nil
}

// writeMarkdownAtomic writes content to path via the standard tmp+rename
// pattern. The tmp file lives in the same directory as path so the
// rename stays on the same filesystem (cross-filesystem rename is not
// atomic). On Windows, os.Rename uses MoveFileEx with replace-existing
// semantics — equivalent to the POSIX behavior for our purposes.
//
// The function does NOT create parent directories — that is the
// caller's responsibility (vaults that need mkdir should do it before
// calling Write, so a missing directory produces a clear ErrWriteFailed
// rather than a half-created tree).
func writeMarkdownAtomic(path string, content []byte) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".write-*.md.tmp")
	if err != nil {
		return fmt.Errorf("create tmp: %w", err)
	}
	tmpName := tmp.Name()

	// Ensure cleanup on any failure path.
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	if _, err = tmp.Write(content); err != nil {
		return fmt.Errorf("write tmp: %w", err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sync tmp: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close tmp: %w", err)
	}
	if err = os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename %s -> %s: %w", tmpName, path, err)
	}
	return nil
}

func resolveDBPath(relPath, docID, absPath string) string {
	if norm := normalizePOSIXRel(relPath); norm != "" {
		return norm
	}
	if docID != "" && !isOSAbs(docID) {
		if norm := normalizePOSIXRel(docID); norm != "" {
			return norm
		}
	}
	return absPath
}

func isOSAbs(p string) bool {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return false
	}
	if filepath.IsAbs(trimmed) {
		return true
	}
	slash := strings.ReplaceAll(trimmed, "\\", "/")
	if strings.HasPrefix(slash, "/") {
		return true
	}
	if len(slash) >= 2 && ((slash[0] >= 'a' && slash[0] <= 'z') || (slash[0] >= 'A' && slash[0] <= 'Z')) && slash[1] == ':' {
		return true
	}
	return false
}

func normalizePOSIXRel(p string) string {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" || isOSAbs(trimmed) {
		return ""
	}
	slash := strings.ReplaceAll(trimmed, "\\", "/")
	cleaned := path.Clean(slash)
	cleaned = strings.TrimPrefix(cleaned, "./")
	if cleaned == "" || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || isOSAbs(cleaned) {
		return ""
	}
	return cleaned
}

// pathToDocID derives a stable document id from an absolute filesystem
// path. It is used when WriteRequest.DocumentID is empty so the caller
// can create a new document without first generating an id externally.
// The current implementation lowercases the path and strips the
// filesystem-specific prefix (e.g. /tmp/foo.md -> tmp/foo.md on Linux);
// this is a deliberate simplification for T3 and will be revisited in
// the policy-engine task (T9) when path scoping lands.
func pathToDocID(path string) string {
	// Normalize: lowercase, strip leading slashes, replace separators
	// with single hyphen. Result is opaque to callers — they should
	// pass DocumentID explicitly when they have one.
	p := filepath.ToSlash(path)
	p = strings.TrimPrefix(p, "/")
	p = strings.ToLower(p)
	p = strings.ReplaceAll(p, "/", "-")
	return "doc-" + p
}

// extractWikilinks returns the set of [[wikilink]] targets found in
// content. The implementation is intentionally lightweight (single-pass
// scan for "[[" + "]]" pairs) — full parser integration lives in
// internal/parser and is out of scope for T3. The slice may contain
// duplicates; downstream consumers dedupe as needed.
func extractWikilinks(content []byte) []string {
	const open, close = "[[", "]]"
	var out []string
	s := string(content)
	for {
		i := strings.Index(s, open)
		if i < 0 {
			break
		}
		s = s[i+len(open):]
		j := strings.Index(s, close)
		if j < 0 {
			break
		}
		target := strings.TrimSpace(s[:j])
		if target != "" {
			out = append(out, target)
		}
		s = s[j+len(close):]
	}
	return out
}

// conflictPayload is the JSON body of the conflict.detected envelope.
// Carries enough context for an operator (or replay tool) to
// reconstruct what was attempted and why it was rejected.
type conflictPayload struct {
	DocumentID string `json:"document_id"`
	Path       string `json:"path"`
	Expected   int64  `json:"expected"`
	Current    int64  `json:"current"`
	Reason     string `json:"reason"`
}

// approvalPayload is the JSON body of the approval.requested
// envelope. It carries enough context for an approval.granted handler
// to match against (correlation_id is the join key).
type approvalPayload struct {
	DocumentID string `json:"document_id"`
	Path       string `json:"path"`
	Actor      string `json:"actor"`
	Decision   string `json:"decision"`
}

// emitApprovalRequested writes an approval.requested envelope in a
// fresh transaction. Best-effort — failures are swallowed because the
// caller is already returning ErrApprovalRequired; the human-facing
// error matters more than the forensic event here.
//
// ADR-044 §P4 + ADR-050 §DR-3: this event lets operators correlate a
// held-back write with the eventual approval.granted (or timeout).
func (w *Writer) emitApprovalRequested(ctx context.Context, documentID string, req WriteRequest, decision policy.Decision) {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback() }()

	env := event_runtime.NewEnvelope("approval.requested", documentID)
	env.Actor = req.Actor
	env.CorrelationID = req.CorrelationID
	env.CausationID = req.CausationID
	env.Payload, _ = json.Marshal(approvalPayload{
		DocumentID: documentID,
		Path:       req.Path,
		Actor:      req.Actor,
		Decision:   decision.String(),
	})

	if err := w.log.Append(ctx, tx, env); err != nil {
		return
	}
	_ = tx.Commit()
}

// emitConflictDetected writes a conflict.detected envelope to the
// event_log in a fresh transaction. Best-effort: if the emit itself
// fails (DB unavailable mid-write) the error is swallowed because the
// caller is already returning a more important error to the user —
// losing the forensic event is unfortunate but not worse than losing
// the rejection response.
//
// ADR-044 §P4: this event is emitted when the precondition check fails
// so that operators can correlate the rejection with subsequent
// retry attempts and so that `mem replay` can show the chain.
func (w *Writer) emitConflictDetected(ctx context.Context, documentID string, req WriteRequest, expected int64, preconditionErr error) {
	// Pull Current from *PreconditionError when available; fall back
	// to -1 (sentinel meaning "unknown") otherwise.
	current := int64(-1)
	var pe *PreconditionError
	if errors.As(preconditionErr, &pe) {
		current = pe.Current
	}

	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return // best-effort
	}
	defer func() { _ = tx.Rollback() }()

	env := event_runtime.NewEnvelope("conflict.detected", documentID)
	env.Actor = req.Actor
	env.CorrelationID = req.CorrelationID
	env.CausationID = req.CausationID
	env.Payload, _ = json.Marshal(conflictPayload{
		DocumentID: documentID,
		Path:       req.Path,
		Expected:   expected,
		Current:    current,
		Reason:     "precondition_failed",
	})

	if err := w.log.Append(ctx, tx, env); err != nil {
		return // best-effort
	}
	_ = tx.Commit()
}
