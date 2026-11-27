package mcp

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/store"
)

// CortexBacklinkItem representa uma nota que referencia a nota consultada no grafo.
type CortexBacklinkItem struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	Title    string `json:"title"`
	MTime    int64  `json:"mtime"`
	Size     int64  `json:"size"`
	Category string `json:"category,omitempty"`
	Abstract string `json:"abstract,omitempty"`
}

// NoteSummaryItem representa um resumo de nota retornado por /api/cortex/notes/summary.
type NoteSummaryItem struct {
	Path  string   `json:"path"`
	Title string   `json:"title"`
	Tags  []string `json:"tags,omitempty"`
	Size  int64    `json:"size"`
	MTime int64    `json:"mtime"`
}

// handleCortexNotesSummary retorna árvore/lista de notas com contadores e tags.
func (h *HTTPServer) handleCortexNotesSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido (esperado GET)")
		return
	}

	repo := strings.TrimSpace(r.URL.Query().Get("repository"))
	folder := strings.TrimSpace(r.URL.Query().Get("folder"))

	notes := make([]NoteSummaryItem, 0)
	tags := make([]store.VaultTag, 0)

	va := h.server.VaultAccess()
	if va != nil && va.ListDocuments != nil {
		docs, err := va.ListDocuments(r.Context(), repo, "", folder)
		if err == nil {
			for _, d := range docs {
				notes = append(notes, NoteSummaryItem{
					Path:  d.Path,
					Title: d.Title,
					Size:  d.Size,
					MTime: d.MTime,
				})
			}
		}
	}
	if va != nil && va.ListTags != nil {
		vaultTags, err := va.ListTags(r.Context(), repo, store.TagFilter{Folder: folder})
		if err == nil && vaultTags != nil {
			tags = vaultTags
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"total":       len(notes),
		"total_notes": len(notes),
		"total_tags":  len(tags),
		"notes":       notes,
		"tags":        tags,
	})
}

// handleCortexNotesWikilinks retorna sugestões de autocomplete para [[wikilinks]] via ?q=.
func (h *HTTPServer) handleCortexNotesWikilinks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido (esperado GET)")
		return
	}

	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	repo := strings.TrimSpace(r.URL.Query().Get("repository"))

	type suggestion struct {
		Path  string `json:"path"`
		Title string `json:"title"`
		Label string `json:"label"`
	}
	suggestions := make([]suggestion, 0)

	va := h.server.VaultAccess()
	if va != nil && va.ListDocuments != nil {
		docs, err := va.ListDocuments(r.Context(), repo, "", "")
		if err == nil {
			for _, d := range docs {
				titleLower := strings.ToLower(d.Title)
				pathLower := strings.ToLower(d.Path)
				if query == "" || strings.HasPrefix(titleLower, query) || strings.HasPrefix(pathLower, query) ||
					strings.Contains(titleLower, query) || strings.Contains(pathLower, query) {
					label := d.Title
					if label == "" {
						label = d.Path
					}
					suggestions = append(suggestions, suggestion{
						Path:  d.Path,
						Title: d.Title,
						Label: label,
					})
				}
			}
		}
	}

	sort.Slice(suggestions, func(i, j int) bool {
		return suggestions[i].Path < suggestions[j].Path
	})
	if len(suggestions) > 25 {
		suggestions = suggestions[:25]
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"query":       r.URL.Query().Get("q"),
		"suggestions": suggestions,
	})
}

// handleCortexNotesTags gerencia GET/POST /api/cortex/notes/tags (tags e backlinks).
func (h *HTTPServer) handleCortexNotesTags(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		notePath := strings.TrimSpace(r.URL.Query().Get("path"))
		tagName := strings.TrimSpace(r.URL.Query().Get("tag"))
		repo := strings.TrimSpace(r.URL.Query().Get("repository"))

		tags := make([]store.VaultTag, 0)
		backlinks := make([]CortexBacklinkItem, 0)
		taggedDocs := make([]store.VaultDocument, 0)
		taggedPaths := make([]string, 0)
		seenBacklinks := make(map[string]bool)

		appendBacklink := func(item CortexBacklinkItem) {
			key := item.ID
			if key == "" {
				key = item.Path
			}
			if key == "" || seenBacklinks[key] {
				return
			}
			seenBacklinks[key] = true
			backlinks = append(backlinks, item)
		}

		va := h.server.VaultAccess()
		var resolvedDoc *store.VaultDocument
		if notePath != "" && va != nil && va.FindDocument != nil {
			if doc, err := va.FindDocument(r.Context(), repo, notePath); err == nil {
				resolvedDoc = &doc
			}
		}

		if va != nil && va.ListTags != nil {
			filter := store.TagFilter{}
			if resolvedDoc != nil {
				filter.DocumentID = resolvedDoc.ID
			}
			if list, err := va.ListTags(r.Context(), repo, filter); err == nil && list != nil {
				tags = list
			}
		}

		// Mescla tags adicionadas via POST em memória para a nota solicitada.
		if notePath != "" {
			h.cortex.mu.RLock()
			extra := h.cortex.noteTags[notePath]
			h.cortex.mu.RUnlock()
			existingKeys := make(map[string]bool, len(tags))
			for _, t := range tags {
				existingKeys[t.Key] = true
			}
			for _, rawTag := range extra {
				key := store.CanonicalTagKey(rawTag)
				if key != "" && !existingKeys[key] {
					tags = append(tags, store.VaultTag{
						Tag:   store.DisplayTag(rawTag),
						Key:   key,
						Count: 1,
					})
					existingKeys[key] = true
				}
			}

			// Backlinks reais de entrada no grafo (graph_edges) para a nota selecionada.
			targetID := notePath
			altTargetID := ""
			if resolvedDoc != nil && resolvedDoc.ID != "" {
				targetID = resolvedDoc.ID
				if resolvedDoc.Path != "" && resolvedDoc.Path != resolvedDoc.ID {
					altTargetID = resolvedDoc.Path
				}
			}
			effectiveRepo := repo
			if effectiveRepo == "" && h.server != nil {
				effectiveRepo = strings.TrimSpace(h.server.DefaultRepository())
			}
			for _, item := range h.queryIncomingBacklinks(r.Context(), effectiveRepo, targetID, altTargetID) {
				appendBacklink(item)
			}
		}

		if tagName != "" && va != nil && va.FindDocumentsByTag != nil {
			if docs, err := va.FindDocumentsByTag(r.Context(), repo, tagName); err == nil && docs != nil {
				taggedDocs = docs
				seenPaths := make(map[string]bool, len(docs))
				for _, d := range docs {
					if d.Path != "" && !seenPaths[d.Path] {
						seenPaths[d.Path] = true
						taggedPaths = append(taggedPaths, d.Path)
					}
					appendBacklink(CortexBacklinkItem{
						ID:    d.ID,
						Path:  d.Path,
						Title: d.Title,
						MTime: d.MTime,
						Size:  d.Size,
					})
				}
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"path":         notePath,
			"tag":          tagName,
			"tags":         tags,
			"backlinks":    backlinks,
			"tagged_docs":  taggedDocs,
			"tagged_paths": taggedPaths,
		})

	case http.MethodPost:
		var req struct {
			Path string `json:"path"`
			Tag  string `json:"tag"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		notePath := strings.TrimSpace(req.Path)
		tagDisplay := store.DisplayTag(req.Tag)
		tagKey := store.CanonicalTagKey(req.Tag)
		if notePath == "" || tagKey == "" {
			writeJSONError(w, http.StatusBadRequest, "Campos 'path' e 'tag' são obrigatórios")
			return
		}

		h.cortex.mu.Lock()
		current := h.cortex.noteTags[notePath]
		found := false
		for _, t := range current {
			if store.CanonicalTagKey(t) == tagKey {
				found = true
				break
			}
		}
		if !found {
			current = append(current, tagDisplay)
			h.cortex.noteTags[notePath] = current
		}
		updated := append([]string(nil), current...)
		h.cortex.mu.Unlock()

		writeJSON(w, http.StatusOK, map[string]any{
			"path": notePath,
			"tag":  tagDisplay,
			"key":  tagKey,
			"tags": updated,
		})

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}

func (h *HTTPServer) queryIncomingBacklinks(ctx context.Context, repo, targetID, altTargetID string) []CortexBacklinkItem {
	sq, pg := h.cortexBackends()
	if targetID == "" && altTargetID == "" {
		return nil
	}
	if altTargetID == targetID {
		altTargetID = ""
	}

	var items []CortexBacklinkItem
	switch {
	case pg != nil && pg.DB() != nil:
		rows, err := pg.DB().QueryContext(ctx, `
			SELECT DISTINCT d.id, d.path, COALESCE(d.title, ''), COALESCE(d.size, 0), COALESCE(d.mtime, 0),
			       COALESCE(d.category, 'resource'), COALESCE(d.abstract, '')
			FROM graph_edges ge
			JOIN documents d ON d.id = ge.source_id AND d.repository = ge.repository
			WHERE ($1 = '' OR ge.repository = $1)
			  AND (ge.target_id = $2 OR ($3 <> '' AND ge.target_id = $3))
			  AND ge.source_id <> ge.target_id
			ORDER BY d.path ASC
		`, repo, targetID, altTargetID)
		if err != nil {
			return nil
		}
		defer rows.Close()
		for rows.Next() {
			var item CortexBacklinkItem
			if scanErr := rows.Scan(&item.ID, &item.Path, &item.Title, &item.Size, &item.MTime, &item.Category, &item.Abstract); scanErr == nil {
				items = append(items, item)
			}
		}

	case sq != nil:
		rows, err := sq.QueryContext(ctx, `
			SELECT DISTINCT d.id, d.path, COALESCE(d.title, ''), COALESCE(d.size, 0), COALESCE(d.mtime, 0),
			       COALESCE(d.category, 'resource'), COALESCE(d.abstract, '')
			FROM graph_edges ge
			JOIN documents d ON d.id = ge.source_id
			WHERE (ge.target_id = ? OR (? <> '' AND ge.target_id = ?))
			  AND ge.source_id <> ge.target_id
			ORDER BY d.path ASC
		`, targetID, altTargetID, altTargetID)
		if err != nil {
			rows, err = sq.QueryContext(ctx, `
				SELECT DISTINCT d.id, d.path, COALESCE(d.title, ''), COALESCE(d.size, 0), COALESCE(d.mtime, 0)
				FROM graph_edges ge
				JOIN documents d ON d.id = ge.source_id
				WHERE (ge.target_id = ? OR (? <> '' AND ge.target_id = ?))
				  AND ge.source_id <> ge.target_id
				ORDER BY d.path ASC
			`, targetID, altTargetID, altTargetID)
			if err != nil {
				return nil
			}
			defer rows.Close()
			for rows.Next() {
				var item CortexBacklinkItem
				if scanErr := rows.Scan(&item.ID, &item.Path, &item.Title, &item.Size, &item.MTime); scanErr == nil {
					item.Category = "resource"
					items = append(items, item)
				}
			}
			return items
		}
		defer rows.Close()
		for rows.Next() {
			var item CortexBacklinkItem
			if scanErr := rows.Scan(&item.ID, &item.Path, &item.Title, &item.Size, &item.MTime, &item.Category, &item.Abstract); scanErr == nil {
				items = append(items, item)
			}
		}
	}
	return items
}

// handleCortexProposals gerencia GET/POST/PATCH /api/cortex/proposals (ADR-069, ADR-073).
func (h *HTTPServer) handleCortexProposals(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		repo := strings.TrimSpace(r.URL.Query().Get("repository"))
		status := strings.TrimSpace(r.URL.Query().Get("status"))
		proposals, err := h.server.ListProposals(r.Context(), repo, status)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if proposals == nil {
			proposals = []NoteProposal{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"proposals": proposals})

	case http.MethodPatch:
		var req struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		id := strings.TrimSpace(req.ID)
		status := strings.TrimSpace(req.Status)
		if id == "" || status == "" {
			writeJSONError(w, http.StatusBadRequest, "Campos 'id' e 'status' são obrigatórios")
			return
		}
		if err := h.server.UpdateProposalStatus(r.Context(), id, status); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "Proposta não encontrada")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"updated": true, "id": id, "status": status})

	case http.MethodPost:
		var req struct {
			ID          string   `json:"id"`
			Repository  string   `json:"repository"`
			TargetFiles []string `json:"target_files"`
			TargetPath  string   `json:"target_path"`
			Operation   string   `json:"operation"`
			Title       string   `json:"title"`
			Heading     string   `json:"heading"`
			Content     string   `json:"content"`
			Status      string   `json:"status"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		// Status update shorthand via POST {"id": "...", "status": "..."}
		if strings.TrimSpace(req.ID) != "" && strings.TrimSpace(req.Status) != "" &&
			strings.TrimSpace(req.Operation) == "" && len(req.TargetFiles) == 0 && strings.TrimSpace(req.TargetPath) == "" {
			if err := h.server.UpdateProposalStatus(r.Context(), req.ID, req.Status); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					writeJSONError(w, http.StatusNotFound, "Proposta não encontrada")
					return
				}
				writeJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"updated": true, "id": strings.TrimSpace(req.ID), "status": strings.TrimSpace(req.Status)})
			return
		}

		prop := NoteProposal{
			ID:          req.ID,
			Repository:  req.Repository,
			TargetFiles: req.TargetFiles,
			TargetPath:  req.TargetPath,
			Operation:   req.Operation,
			Title:       req.Title,
			Heading:     req.Heading,
			Content:     req.Content,
			Status:      req.Status,
		}
		norm, err := normalizeNoteProposal(prop)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		norm.Content = formatProposalMarkdown(norm)
		if err := h.server.AddProposalWithError(norm); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, norm)

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}
