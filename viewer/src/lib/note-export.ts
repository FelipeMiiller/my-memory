/**
 * Exportação de notas do Cérebro (ADR-076 D-1, D-2).
 *
 * Funções puras: derivam o nome do arquivo exportado e o conteúdo que vai
 * para o disco. A gravação no browser (download) fica na camada de UI —
 * aqui só mora a regra, para que o comportamento seja testável sem DOM.
 */

/** Uma nota pronta para exportação. */
export interface ExportableNote {
  /** Caminho da nota no vault, relativo à raiz do repositório. */
  path: string
  /** Conteúdo completo da nota, incluindo o frontmatter. */
  content: string
}

/** Uma nota convertida em arquivo exportável. */
export interface ExportedNote {
  /** Nome do arquivo baixado. */
  fileName: string
  /** Caminho de origem no vault. */
  sourcePath: string
  /** Conteúdo exportado (idêntico ao do vault). */
  content: string
}

/**
 * Deriva o nome do arquivo exportado a partir do caminho da nota
 * (AC-04-03).
 *
 * `docs/adr/075-anotacao.md` → `docs-adr-075-anotacao.md`: o separador de
 * pasta vira hífen e a extensão `.md` é preservada.
 */
export function deriveExportFileName(notePath: string): string {
  const trimmed = notePath.trim().replace(/^\/+/, "")
  if (!trimmed) return "nota.md"
  const flattened = trimmed.replace(/\//g, "-")
  return flattened.toLowerCase().endsWith(".md") ? flattened : `${flattened}.md`
}

/**
 * Prepara a exportação de uma nota (AC-04-01, AC-04-02).
 *
 * O conteúdo exportado é o **conteúdo completo** da nota, incluindo o
 * frontmatter, exatamente como está no vault — a exportação não reescreve
 * nem normaliza nada.
 */
export function prepareNoteExport(note: ExportableNote): ExportedNote {
  return {
    fileName: deriveExportFileName(note.path),
    sourcePath: note.path,
    content: note.content,
  }
}

/**
 * Prepara a exportação de múltiplas notas (AC-05-01, AC-05-02).
 *
 * Cada nota vira um arquivo individual; a ordem de entrada é preservada.
 */
export function prepareNotesExport(notes: ExportableNote[]): ExportedNote[] {
  return notes.map(prepareNoteExport)
}

/** Resumo da exportação de múltiplas notas (AC-05-03). */
export interface ExportSummary {
  /** Quantidade de notas exportadas com sucesso. */
  exported: number
  /** Quantidade de notas que falharam. */
  failed: number
  /** Mensagens de erro, na ordem das falhas. */
  errors: string[]
}

/**
 * Resume o resultado de uma exportação (AC-05-03).
 *
 * `results` traz o desfecho de cada nota exportada; as entradas com `error`
 * preenchido contam como falha.
 */
export function summarizeExport(
  results: Array<{ ok: boolean; error?: string }>
): ExportSummary {
  const errors: string[] = []
  let exported = 0
  let failed = 0
  for (const result of results) {
    if (result.ok) {
      exported += 1
      continue
    }
    failed += 1
    errors.push(result.error ?? "Falha desconhecida na exportação.")
  }
  return { exported, failed, errors }
}
