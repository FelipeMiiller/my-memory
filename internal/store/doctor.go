package store

import (
	"context"
	"database/sql"
)

// HealthScoreApplicable reports whether the report's Health Score can be read
// as a verdict.
//
// The metric is a ratio over the indexed documents: without documents there is
// no denominator, so the score does not apply (ISSUE-019). A vault that was
// never indexed is not a sick vault — there is nothing to penalize. This is the
// single rule of applicability: the calculation and every consumer ask it.
func (r DoctorReport) HealthScoreApplicable() bool {
	return r.TotalDocuments > 0
}

// CalculateHealthScore computes the Health Score (0-100) from the anomalies
// found in the report.
//
// The penalties are the ones established in ADR-013: 5 points per dead link
// (max 40), the orphan ratio times 40 (max 30), 5 points per self-loop
// (max 15) and 2 points per desynchronized chunk (max 15).
//
// A report with no indexed documents returns 0: the score has no denominator,
// so it does not apply, and 0 here is an inert value — never a verdict. The
// caller must consult HealthScoreApplicable before presenting it (ISSUE-019).
func CalculateHealthScore(report DoctorReport) int {
	if !report.HealthScoreApplicable() {
		return 0
	}

	score := 100

	// Penalidade por Dead Links: até 40 pontos (5 pts cada)
	//
	// O link NÃO VERIFICÁVEL penaliza como link morto: o doctor não tem
	// prova de que o alvo existe, e limpar a suspeita sem prova é o
	// verde-mentira que a ISSUE-033 verificou.
	//
	// O link FORA DO ÍNDICE POR DECISÃO não penaliza: o arquivo existe no
	// disco e o Obsidian resolve — punir uma decisão de configuração como se
	// fosse doença é o que a ISSUE-039 veio corrigir.
	deadPenalty := (len(report.DeadLinks) + len(report.UnverifiableLinks)) * 5
	if deadPenalty > 40 {
		deadPenalty = 40
	}
	score -= deadPenalty

	// Penalidade por Orphan Notes: até 30 pontos proporcional
	orphanRatio := float64(len(report.OrphanNotes)) / float64(report.TotalDocuments)
	orphanPenalty := int(orphanRatio * 40.0)
	if orphanPenalty > 30 {
		orphanPenalty = 30
	}
	score -= orphanPenalty

	// Penalidade por Self-Loops: até 15 pontos (5 pts cada)
	loopPenalty := len(report.SelfLoops) * 5
	if loopPenalty > 15 {
		loopPenalty = 15
	}
	score -= loopPenalty

	// Penalidade por Chunks dessincronizados: até 15 pontos (2 pts cada)
	desyncPenalty := len(report.DesyncedChunks) * 2
	if desyncPenalty > 15 {
		desyncPenalty = 15
	}
	score -= desyncPenalty

	if score < 0 {
		score = 0
	}
	return score
}

// querier e o que o doctor precisa para listar candidatos: tanto o pool
// quanto a transacao da correcao implementam.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// legacyNodeCounts conta os nós do grafo que não são a identidade canônica
// de um documento (`documents.id`) nem um nó de código (`code_symbol`).
//
// ADR-066: são os nós do OUTRO lado da fenda — os que o indexador antigo
// gravava com o id de título. O primeiro número conta todos; o segundo
// conta só os que estão SEM GRAU, que é exatamente o que a correção remove.
//
// O nó de um alvo não resolvido (o texto do wikilink) tem grau: ele é a
// representação viva de um link rompido, e o `mem doctor` precisa dele
// visível (ADR-063).
func legacyNodeCounts(ctx context.Context, q querier, repo string) (total int, orphans int, err error) {
	err = q.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN NOT EXISTS (
		           SELECT 1 FROM graph_edges e
		           WHERE e.repository = $1 AND (e.source_id = n.id OR e.target_id = n.id)
		       ) THEN 1 ELSE 0 END), 0)
		FROM graph_nodes n
		WHERE n.repository = $1
		  AND n.type <> 'code_symbol'
		  AND n.id NOT IN (SELECT id FROM documents WHERE repository = $1)
	`, repo).Scan(&total, &orphans)
	if err != nil {
		return 0, 0, err
	}
	return total, orphans, nil
}

// deadLinkCandidates lista as arestas que o SQL suspeita de link morto: o
// alvo nao bate com documento indexado, titulo, tag conhecida nem simbolo de
// codigo.
//
// A suspeita nao e veredito. O candidato so e link rompido depois de a
// checagem em disco dizer que o alvo nao existe; se existir, o link esta fora
// do indice por decisao (ISSUE-039).
//
// O filtro e por repository, como o resto do doctor: a mesma query, com o
// escopo do repositorio auditado.
func deadLinkCandidates(ctx context.Context, q querier, repo string) ([]LinkCandidate, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT e.source_id, e.target_id, e.relation
		FROM graph_edges e
		WHERE e.repository = $1
		  AND e.target_id NOT LIKE '#%'
		  AND e.target_id NOT IN (SELECT id FROM documents WHERE repository = $1)
		  AND e.target_id NOT IN (SELECT title FROM documents WHERE repository = $1)
		  AND e.target_id NOT IN (SELECT id FROM graph_nodes WHERE repository = $1 AND type = 'code_symbol')
		  AND e.target_id NOT IN (
		      SELECT tag FROM document_tags WHERE repository = $1
		      UNION
		      SELECT tag_key FROM document_tags WHERE repository = $1
		  )
		ORDER BY e.source_id, e.target_id
	`, repo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []LinkCandidate
	for rows.Next() {
		var c LinkCandidate
		if err := rows.Scan(&c.SourceID, &c.TargetID, &c.Relation); err != nil {
			return nil, err
		}
		candidates = append(candidates, c)
	}
	return candidates, rows.Err()
}

// deleteBrokenEdges apaga exatamente as arestas listadas como rompidas.
//
// O lote vai em um statement so (unnest): no Postgres remoto cada round-trip
// custa ~268 ms (medido no Neon), e um --fix com centenas de arestas viraria
// minutos de espera. Aresta cujo alvo existe em disco e aresta nao
// verificavel nunca chegam aqui — a correcao apaga so o que o relatorio
// provou quebrado.
func deleteBrokenEdges(ctx context.Context, tx *sql.Tx, repo string, broken []DeadLink) (int64, error) {
	if len(broken) == 0 {
		return 0, nil
	}

	sourceIDs := make([]string, 0, len(broken))
	targetIDs := make([]string, 0, len(broken))
	relations := make([]string, 0, len(broken))
	for _, dl := range broken {
		sourceIDs = append(sourceIDs, dl.SourceID)
		targetIDs = append(targetIDs, dl.TargetID)
		relations = append(relations, dl.Relation)
	}

	res, err := tx.ExecContext(ctx, `
		DELETE FROM graph_edges
		WHERE repository = $1
		  AND (source_id, target_id, relation) IN (
		      SELECT * FROM unnest($2::text[], $3::text[], $4::text[])
		  )
	`, repo, sourceIDs, targetIDs, relations)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// DiagnoseHealth audita a integridade topológica do grafo e tabelas relacionais no PostgreSQL
//
// vaultRoot é a raiz do vault no disco: com ela, o doctor distingue o link
// rompido do link que aponta para material fora do índice por decisão. Raiz
// vazia ou ilegível deixa os links não verificáveis: a suspeita mantém a
// penalidade e o score fica provisório.
func (s *PostgresStore) DiagnoseHealth(ctx context.Context, repo string, vaultRoot string) (*DoctorReport, error) {
	if repo == "" {
		repo = "default"
	}

	report := &DoctorReport{
		DeadLinks:         []DeadLink{},
		OutOfIndexLinks:   []OutOfIndexLink{},
		UnverifiableLinks: []DeadLink{},
		OrphanNotes:       []OrphanNote{},
		SelfLoops:         []SelfLoop{},
		DesyncedChunks:    []DesyncedChunk{},
		OrthographyIssues: []PortugueseOrthographyIssue{},
	}

	// 1. Contagens gerais
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM documents WHERE repository = $1`, repo).Scan(&report.TotalDocuments)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM chunks WHERE repository = $1`, repo).Scan(&report.TotalChunks)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM graph_edges WHERE repository = $1`, repo).Scan(&report.TotalEdges)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM graph_nodes WHERE repository = $1`, repo).Scan(&report.TotalNodes)
	// ADR-057: documentos indexados antes de mtime existir ficam com 0. Reportar
	// a contagem torna a lacuna visível em vez de silenciosa.
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM documents WHERE repository = $1 AND COALESCE(mtime, 0) = 0`, repo).Scan(&report.MissingMTimeCount)
	// ADR-066: nós que não são `documents.id` nem `code_symbol` — o outro
	// lado da fenda da identidade do nó.
	if total, orphans, err := legacyNodeCounts(ctx, s.db, repo); err == nil {
		report.LegacyNodeCount = total
		report.OrphanLegacyNodeCount = orphans
	}

	// 2. Dead Links (arestas que apontam para notas inexistentes, ignorando tags)
	//
	// O alvo de uma aresta `references_code` (ADR-061) é um NÓ de código
	// (`type='code_symbol'`, id = "code:<repository>:<qualified_name>") — ele
	// não é documento, mas também não está quebrado: o nó existe no grafo.
	// Sem esta cláusula, todas as arestas da ponte contavam como link morto
	// (ISSUE-036). O escopo de repositório é o mesmo da aresta: no PostgreSQL
	// a identidade do nó é (repository, id).
	// 2. Links: o SQL levanta a suspeita, o disco decide.
	//
	// O alvo de uma aresta `references_code` (ADR-061) é um NÓ de código
	// (`type='code_symbol'`, id = "code:<repository>:<qualified_name>") — ele
	// não é documento, mas também não está quebrado: o nó existe no grafo.
	// Sem esta cláusula, todas as arestas da ponte contavam como link morto
	// (ISSUE-036). O escopo de repositório é o mesmo da aresta: no PostgreSQL
	// a identidade do nó é (repository, id).
	//
	// A suspeita vai para a checagem em disco: o alvo que resolve para um
	// arquivo do vault está fora do índice por decisão, e o alvo que não
	// resolve é link rompido. Sem raiz legível, todos ficam não verificáveis
	// e o score é provisório.
	if candidates, err := deadLinkCandidates(ctx, s.db, repo); err == nil {
		report.ApplyLinkClassification(ClassifyLinks(candidates, NewVaultResolver(vaultRoot)))
	}

	// 3. Orphan Notes (documentos sem conexões de entrada ou saída).
	// ISSUE-006 (2026-09-18): docs by-design (ADRs, specs, skills, configs, .github)
	// são excluídos da contagem de órfãos — eles existem para leitura isolada, não
	// como hubs do grafo. Sem isso, o Health Score fica saturado em ~74/100 só
	// porque a maioria dos docs do repo é by-design.
	// ADR-075 D-3: `notes/capturas/` entra na mesma lista — uma anotação avulsa
	// (sem vínculo a documento) é by-design por definição, e capturar não pode
	// degradar o Health Score do Cérebro.
	orphanRows, err := s.db.QueryContext(ctx, `
		SELECT id, title
		FROM documents
		WHERE repository = $1
		  AND id NOT IN (SELECT source_id FROM graph_edges WHERE repository = $1)
		  AND id NOT IN (SELECT target_id FROM graph_edges WHERE repository = $1)
		  AND title NOT IN (SELECT target_id FROM graph_edges WHERE repository = $1)
		  AND (path NOT LIKE '%docs\adr\%' AND path NOT LIKE '%docs/adr/%')
		  AND (path NOT LIKE '%.specs\%'   AND path NOT LIKE '%.specs/%')
		  AND (path NOT LIKE '%.agents\skills\%' AND path NOT LIKE '%.agents/skills/%')
		  AND (path NOT LIKE '%.memory\%'  AND path NOT LIKE '%.memory/%')
		  AND (path NOT LIKE '%.github\%'  AND path NOT LIKE '%.github/%')
		  AND (path NOT LIKE '%notes\capturas\%' AND path NOT LIKE '%notes/capturas/%')
		ORDER BY title
	`, repo)
	if err == nil {
		defer orphanRows.Close()
		for orphanRows.Next() {
			var on OrphanNote
			if err := orphanRows.Scan(&on.ID, &on.Title); err == nil {
				report.OrphanNotes = append(report.OrphanNotes, on)
			}
		}
	}

	// 4. Self-Loops (arestas onde source_id = target_id)
	loopRows, err := s.db.QueryContext(ctx, `
		SELECT source_id, relation
		FROM graph_edges
		WHERE repository = $1 AND source_id = target_id
		ORDER BY source_id
	`, repo)
	if err == nil {
		defer loopRows.Close()
		for loopRows.Next() {
			var sl SelfLoop
			if err := loopRows.Scan(&sl.NodeID, &sl.Relation); err == nil {
				report.SelfLoops = append(report.SelfLoops, sl)
			}
		}
	}

	// 5. Chunks dessincronizados (sem embedding REAL: ausente OU vetor zero)
	//
	// O vetor zero é o defeito da ISSUE-040: ele preenche a coluna, então o
	// filtro antigo (`embedding IS NULL`) não o enxerga — e o vault sem um
	// único vetor real passava como saudável.
	//
	// A comparação do zero não precisa de literal de 384 dimensões: o
	// pgvector dá o produto interno negativo em `<#>`, e `v <#> v = -||v||²`,
	// que vale zero só quando o vetor É o vetor zero (||v||² = 0 ⟺ v = 0).
	//
	// O Issue diz qual dos dois casos é: ausente é falta de provider; zero é
	// provider que gravou lixo — e os dois merecem conserto diferente.
	desyncRows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.document_id,
		       CASE WHEN c.embedding IS NULL THEN 'Missing vector embedding'
		            ELSE 'Zero vector embedding' END AS issue
		FROM chunks c
		WHERE c.repository = $1
		  AND (c.embedding IS NULL OR (c.embedding <#> c.embedding) = 0)
		ORDER BY c.id
	`, repo)
	if err == nil {
		defer desyncRows.Close()
		for desyncRows.Next() {
			var dc DesyncedChunk
			if err := desyncRows.Scan(&dc.ChunkID, &dc.DocumentID, &dc.Issue); err == nil {
				report.DesyncedChunks = append(report.DesyncedChunks, dc)
			}
		}
	}

	// 6. Cálculo de Health Score (0 a 100). ISSUE-019: a guarda que pulava o
	// cálculo inteiro quando o vault não tinha documentos deixava o score no
	// valor inicial (100) — nota máxima para um vault que não existe. Agora a
	// matemática vive em CalculateHealthScore, compartilhada com o SQLite, e o
	// score só existe quando há denominador.
	report.HealthScore = CalculateHealthScore(*report)

	// 7. Aviso de ortografia (ISSUE-017). Fica DEPOIS do Health Score de propósito:
	// "sao" e "são" tokenizam diferente e a busca falha, mas isso não é corrupção
	// de dado — não pode virar penalidade sem decisão de produto.
	acc := &OrthographyAccumulator{}
	titleRows, err := s.db.QueryContext(ctx, `
		SELECT id, title FROM documents
		WHERE repository = $1 AND title IS NOT NULL
	`, repo)
	if err == nil {
		for titleRows.Next() {
			var id, title string
			if err := titleRows.Scan(&id, &title); err == nil {
				acc.Add(id, title)
			}
		}
		titleRows.Close()
	}
	abstractRows, err := s.db.QueryContext(ctx, `
		SELECT id, abstract FROM documents
		WHERE repository = $1 AND abstract IS NOT NULL
	`, repo)
	if err == nil {
		for abstractRows.Next() {
			var id, abstract string
			if err := abstractRows.Scan(&id, &abstract); err == nil {
				acc.Add(id, abstract)
			}
		}
		abstractRows.Close()
	}
	chunkRows, err := s.db.QueryContext(ctx, `
		SELECT c.document_id, c.content FROM chunks c
		WHERE c.repository = $1
	`, repo)
	if err == nil {
		for chunkRows.Next() {
			var documentID, content string
			if err := chunkRows.Scan(&documentID, &content); err == nil {
				acc.Add(documentID, content)
			}
		}
		chunkRows.Close()
	}
	report.OrthographyDocuments, report.OrthographyIssues = acc.Report(OrthographyIssueLimit)

	return report, nil
}

// FixHealthIssues repara anomalias conhecidas do grafo no PostgreSQL (remove self-loops e links mortos)
//
// A correção apaga exatamente as arestas que o relatório lista como link
// rompido. Aresta cujo alvo existe em disco (fora do índice por decisão) e
// aresta não verificável são preservadas: sem prova de que estão quebradas,
// apagá-las seria perder link vivo.
func (s *PostgresStore) FixHealthIssues(ctx context.Context, repo string, vaultRoot string) (int, error) {
	if repo == "" {
		repo = "default"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	resLoops, err := tx.ExecContext(ctx, `
		DELETE FROM graph_edges WHERE repository = $1 AND source_id = target_id
	`, repo)
	if err != nil {
		return 0, err
	}
	loopsFixed, _ := resLoops.RowsAffected()

	// 2. Remove apenas os links comprovadamente rompidos.
	//
	// O que o SQL sozinho suspeitava era apagado inteiro, inclusive o link
	// que aponta para material fora do indice por decisao - um link vivo no
	// Obsidian. Agora a correcao apaga exatamente a lista que o relatorio
	// lista como rompida, e preserva o que nao pode ser provado quebrado.
	candidates, err := deadLinkCandidates(ctx, tx, repo)
	if err != nil {
		return 0, err
	}
	classification := ClassifyLinks(candidates, NewVaultResolver(vaultRoot))
	deadFixed, err := deleteBrokenEdges(ctx, tx, repo, classification.Broken)
	if err != nil {
		return 0, err
	}

	// 3. Remove os nós legados de identidade (ADR-066).
	//
	// São os nós que o indexador antigo gravava com o id de TÍTULO — o
	// outro lado da fenda. A correção remove os que estão SEM GRAU: eles
	// não são mais o alvo de nenhuma aresta (as arestas passam a apontar
	// para o `documents.id` do documento).
	//
	// O nó com GRAU fica: ele é a representação viva de um link rompido —
	// apagar ele apagaria a aresta junto (FK ON DELETE CASCADE) e o
	// `mem doctor` perderia a detecção de link morto (ADR-063).
	res, err := tx.ExecContext(ctx, `
		DELETE FROM graph_nodes n
		WHERE n.repository = $1
		  AND n.type <> 'code_symbol'
		  AND n.id NOT IN (SELECT id FROM documents WHERE repository = $1)
		  AND NOT EXISTS (
		      SELECT 1 FROM graph_edges e
		      WHERE e.repository = $1 AND (e.source_id = n.id OR e.target_id = n.id)
		  )
	`, repo)
	if err != nil {
		return 0, err
	}
	legacyFixed, _ := res.RowsAffected()

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	absCleaned, err := s.CleanupAbsoluteDocumentPathsPostgres(ctx, repo, vaultRoot)
	if err != nil {
		return 0, err
	}

	return int(loopsFixed+deadFixed+int64(legacyFixed)) + absCleaned, nil
}
