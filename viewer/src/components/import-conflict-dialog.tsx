import * as React from "react"
import { Button } from "@/components/ui/button"

/**
 * Diálogo de conflito de importação (ADR-076 D-3).
 *
 * A regra é **por arquivo**: o diálogo pergunta sobre UM arquivo por vez,
 * e os arquivos sem conflito são importados sem interrupção. Um lote de 40
 * arquivos com 2 conflitos não pode gerar 40 diálogos nem bloquear os 38
 * restantes.
 *
 * As três escolhas são fixas por D-3: sobrescrever, renomear ou pular.
 */

/** Escolha do usuário diante de um conflito. */
export type ConflictResolution = "overwrite" | "rename" | "skip"

/** Um conflito exibido no diálogo. */
export interface ImportConflict {
  /** Caminho de destino no vault. */
  path: string
  /** Caminho de origem (relativo ao que foi arrastado). */
  sourcePath?: string
}

/** Propriedades do diálogo. */
export interface ImportConflictDialogProps {
  /** Conflito exibido agora. */
  conflict: ImportConflict | null
  /** Quantidade total de conflitos pendentes (para o contador). */
  pending: number
  /** Chamado com a escolha do usuário. */
  onResolve: (resolution: ConflictResolution) => void
  /** Chamado quando o usuário cancela a importação. */
  onCancel: () => void
}

/**
 * Diálogo de resolução de conflito.
 *
 * A escolha de **renomear** não é decidida aqui: o caminho novo é calculado
 * pelo planejador (`resolveConflictPath`), que conhece o conjunto de nomes
 * já ocupados no vault.
 */
export function ImportConflictDialog({
  conflict,
  pending,
  onResolve,
  onCancel,
}: ImportConflictDialogProps) {
  if (!conflict) return null

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-background/80 backdrop-blur-xs p-4"
      role="dialog"
      aria-modal="true"
      aria-label="Conflito de importação"
    >
      <div className="w-full max-w-md rounded-xl border border-border bg-card p-6 shadow-lg">
        <h3 className="text-base font-semibold text-foreground mb-1">
          Conflito de Importação
        </h3>
        <p className="text-xs text-muted-foreground mb-4">
          Já existe um arquivo com este nome no destino. Escolha o que fazer —
          nada é sobrescrito sem a sua ordem.
        </p>

        <div className="rounded-lg border border-border bg-muted/40 px-3 py-2">
          <p className="text-[10px] uppercase tracking-wide text-muted-foreground">
            Arquivo em conflito
          </p>
          <p className="mt-0.5 break-all font-mono text-xs font-semibold text-foreground">
            {conflict.path}
          </p>
          {conflict.sourcePath && conflict.sourcePath !== conflict.path && (
            <p className="mt-1 break-all text-[11px] text-muted-foreground">
              origem: {conflict.sourcePath}
            </p>
          )}
        </div>

        {pending > 1 && (
          <p className="mt-2 text-[11px] text-muted-foreground">
            {pending} conflito(s) pendente(s) — a pergunta é feita um arquivo
            por vez.
          </p>
        )}

        <div className="mt-4 grid gap-2">
          <Button type="button" size="sm" onClick={() => onResolve("overwrite")}>
            Sobrescrever
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => onResolve("rename")}
          >
            Renomear
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => onResolve("skip")}
          >
            Pular
          </Button>
          <Button type="button" size="sm" variant="ghost" onClick={onCancel}>
            Cancelar importação
          </Button>
        </div>
      </div>
    </div>
  )
}
