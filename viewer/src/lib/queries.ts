import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { callTool, getHealth } from "./mcp-client"
import type {
  CodeNeighborsResponse,
  CodeSearchResponse,
  CommunityResult,
  DoctorReport,
  DriftReport,
  FileMetadataResult,
  HealthPayload,
  HubNode,
  ImpactResult,
  OutlineHeading,
  PageRankNode,
  PathResult,
  ReadNoteResult,
  SurprisingConnection,
  VaultDocument,
  VisualizeGraphResult,
} from "./schemas"
import {
  batchWriteSchema,
  clustersSchema,
  codeNeighborsSchema,
  codeSearchSchema,
  doctorReportSchema,
  driftReportSchema,
  fileMetadataSchema,
  hubsDegreeSchema,
  hubsPagerankSchema,
  impactSchema,
  insightsSchema,
  listFilesSchema,
  noteOutlineSchema,
  pathSchema,
  readNoteSchema,
  visualizeGraphSchema,
  writeNoteSchema,
} from "./schemas"

/**
 * Hooks de leitura do MCP.
 *
 * Todo dado do servidor vive no cache do TanStack Query. Cada hook devolve o
 * `McpToolResult` completo, porque a tela precisa saber se o que chegou foi o
 * `structuredContent` validado ou o texto cru (fallback).
 */

export const queryKeys = {
  health: ["health"] as const,
  doctor: ["doctor"] as const,
  hubs: (algorithm: string) => ["hubs", algorithm] as const,
  clusters: ["clusters"] as const,
  insights: ["insights"] as const,
  files: (ext: string, folder: string) => ["files", ext, folder] as const,
  note: (path: string) => ["note", path] as const,
  outline: (path: string) => ["outline", path] as const,
  metadata: (path: string) => ["metadata", path] as const,
  drift: ["drift"] as const,
  impact: (node: string) => ["impact", node] as const,
  path: (source: string, target: string) => ["path", source, target] as const,
  graph: ["graph"] as const,
  codeSearch: (query: string, limit: number) =>
    ["code", "search", query, limit] as const,
  codeNeighbors: (symbol: string, depth: number, direction: string) =>
    ["code", "neighbors", symbol, depth, direction] as const,
}

export function useHealth() {
  return useQuery({
    queryKey: queryKeys.health,
    queryFn: (): Promise<HealthPayload> => getHealth(),
    staleTime: 15_000,
    retry: 1,
  })
}

export function useDoctor() {
  return useQuery({
    queryKey: queryKeys.doctor,
    queryFn: () =>
      callTool<DoctorReport>("memory_doctor", {}, doctorReportSchema),
    staleTime: 30_000,
  })
}

export function useDegreeHubs() {
  return useQuery({
    queryKey: queryKeys.hubs("degree"),
    queryFn: () =>
      callTool<HubNode[]>(
        "memory_get_hubs",
        { algorithm: "degree" },
        hubsDegreeSchema
      ),
    staleTime: 30_000,
  })
}

export function usePagerankHubs() {
  return useQuery({
    queryKey: queryKeys.hubs("pagerank"),
    queryFn: () =>
      callTool<PageRankNode[]>(
        "memory_get_hubs",
        { algorithm: "pagerank" },
        hubsPagerankSchema
      ),
    staleTime: 30_000,
  })
}

export function useClusters() {
  return useQuery({
    queryKey: queryKeys.clusters,
    queryFn: () =>
      callTool<CommunityResult>("memory_get_clusters", {}, clustersSchema),
    staleTime: 30_000,
  })
}

export function useInsights() {
  return useQuery({
    queryKey: queryKeys.insights,
    queryFn: () =>
      callTool<SurprisingConnection[]>(
        "memory_get_insights",
        {},
        insightsSchema
      ),
    staleTime: 60_000,
  })
}

export function useVaultFiles(ext: string, folder: string) {
  return useQuery({
    queryKey: queryKeys.files(ext, folder),
    queryFn: () =>
      callTool<VaultDocument[]>(
        "memory_list_files",
        { ext, folder },
        listFilesSchema
      ),
    staleTime: 30_000,
  })
}

export function useNoteContent(path: string) {
  return useQuery({
    queryKey: queryKeys.note(path),
    queryFn: () =>
      callTool<ReadNoteResult>("memory_read_note", { path }, readNoteSchema),
    enabled: path !== "",
    staleTime: 30_000,
  })
}

export function useNoteOutline(path: string) {
  return useQuery({
    queryKey: queryKeys.outline(path),
    queryFn: () =>
      callTool<OutlineHeading[]>(
        "memory_note_outline",
        { path },
        noteOutlineSchema
      ),
    enabled: path !== "",
    staleTime: 30_000,
  })
}

export function useFileMetadata(path: string) {
  return useQuery({
    queryKey: queryKeys.metadata(path),
    queryFn: () =>
      callTool<FileMetadataResult>(
        "memory_file_metadata",
        { path },
        fileMetadataSchema
      ),
    enabled: path !== "",
    staleTime: 30_000,
  })
}

export function useDrift() {
  return useQuery({
    queryKey: queryKeys.drift,
    queryFn: () =>
      callTool<DriftReport>("memory_get_drift", {}, driftReportSchema),
    staleTime: 60_000,
  })
}

export function useImpact(node: string) {
  return useQuery({
    queryKey: queryKeys.impact(node),
    queryFn: () =>
      callTool<ImpactResult>(
        "memory_get_impact",
        { node_id: node },
        impactSchema
      ),
    enabled: node !== "",
    staleTime: 30_000,
  })
}

export function useFindPath(source: string, target: string) {
  return useQuery({
    queryKey: queryKeys.path(source, target),
    queryFn: () =>
      callTool<PathResult>("memory_find_path", { source, target }, pathSchema),
    enabled: source !== "" && target !== "",
    staleTime: 30_000,
  })
}

/**
 * Gerar o artefato do grafo é uma **ação**, não uma leitura: a tool escreve o
 * HTML no diretório de artefatos servidos (ADR-059 D-5). Por isso é mutation.
 */
export function useVisualizeGraph() {
  return useMutation({
    mutationKey: queryKeys.graph,
    mutationFn: (variables?: { scope?: string; rootNode?: string; maxDepth?: number }) =>
      callTool<VisualizeGraphResult>(
        "memory_visualize_graph",
        {
          ...(variables?.scope ? { scope: variables.scope } : {}),
          ...(variables?.rootNode ? { root_node: variables.rootNode } : {}),
          ...(variables?.maxDepth ? { max_depth: variables.maxDepth } : {}),
        },
        visualizeGraphSchema
      ),
  })
}

/**
 * Busca estrutural de símbolos do code graph (ADR-061).
 *
 * `memory_code_search` exige `query` — por isso a query só roda com texto
 * não-vazio. Os filtros de tipo e de linguagem são aplicados no cliente
 * (`filterSymbols`), para que a lista não dependa do servidor ter indexado o
 * repositório inteiro.
 */
export function useCodeSearch(query: string, limit: number) {
  return useQuery({
    queryKey: queryKeys.codeSearch(query, limit),
    queryFn: () =>
      callTool<CodeSearchResponse>(
        "memory_code_search",
        { query, limit },
        codeSearchSchema
      ),
    enabled: query.trim() !== "",
    staleTime: 30_000,
  })
}

/**
 * Vizinhos estruturais de um símbolo: o tipo da aresta e o call-site.
 *
 * A tool devolve hoje o JSON no texto (sem `structuredContent`); a
 * normalização para os dois formatos vive em `src/lib/code-view.ts`.
 */
export function useCodeNeighbors(
  symbol: string,
  depth: number,
  direction: string
) {
  return useQuery({
    queryKey: queryKeys.codeNeighbors(symbol, depth, direction),
    queryFn: () =>
      callTool<CodeNeighborsResponse>(
        "memory_code_neighbors",
        { symbol, depth, direction },
        codeNeighborsSchema
      ),
    enabled: symbol.trim() !== "",
    staleTime: 30_000,
  })
}

/**
 * Aresta tipada de uma nota para outra.
 *
 * O destino é o **título** (ou caminho relativo) da nota de destino; o writer
 * materializa a aresta como `[[rel:<relação>:<alvo>]]` no corpo e de forma
 * idempotente — se o corpo já contém `[[alvo]]`, nada é duplicado
 * (ADR-075 D-2).
 */
export interface NoteRelation {
  target: string
  relation?: string
}

export interface WriteNoteVariables {
  path: string
  title?: string
  content: string
  tags?: string[]
  noteType?: string
  relations?: NoteRelation[]
  overwrite?: boolean
  repository?: string
}

/** Uma nota do lote de importação (ADR-076 D-6). */
export interface BatchNoteVariables {
  path: string
  title?: string
  content: string
  tags?: string[]
  noteType?: string
  overwrite?: boolean
  /** `md` (padrão) ou `canvas` (JSON Canvas 1.0). */
  format?: "md" | "canvas"
}

/** Desfecho de uma nota do lote, no structuredContent do MCP. */
export interface BatchWriteItem {
  path: string
  title: string
  format: string
  sha256?: string
  canvas_root_node_id?: string
  canvas_files?: string[]
  indexed?: boolean
}

/** Resposta estruturada da escrita em lote. */
export interface BatchWriteResult {
  written: number
  results: BatchWriteItem[]
}

/**
 * Grava ou atualiza uma nota no vault chamando a tool MCP `memory_write_note`.
 * Dispara reindexação automática no backend e invalida o cache do TanStack Query.
 */
export function useWriteNote() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (variables: WriteNoteVariables) =>
      callTool("memory_write_note", {
        path: variables.path,
        ...(variables.title ? { title: variables.title } : {}),
        content: variables.content,
        ...(variables.tags && variables.tags.length > 0
          ? { tags: variables.tags }
          : {}),
        ...(variables.noteType ? { note_type: variables.noteType } : {}),
        // Vínculo opcional a um documento existente (ADR-075 D-2). Sem
        // `relations`, a nota é gravada avulsa — mesmo caminho de código.
        ...(variables.relations && variables.relations.length > 0
          ? {
              relations: variables.relations.map((relation) => ({
                target: relation.target,
                relation: relation.relation ?? "links_to",
              })),
            }
          : {}),
        overwrite: variables.overwrite ?? true,
        ...(variables.repository ? { repository: variables.repository } : {}),
      }, writeNoteSchema),
    onSuccess: (_, vars) => {
      void queryClient.invalidateQueries({ queryKey: ["files"] })
      void queryClient.invalidateQueries({ queryKey: queryKeys.note(vars.path) })
      void queryClient.invalidateQueries({
        queryKey: queryKeys.metadata(vars.path),
      })
      void queryClient.invalidateQueries({
        queryKey: queryKeys.outline(vars.path),
      })
      void queryClient.invalidateQueries({ queryKey: queryKeys.graph })
    },
  })
}

/**
 * Grava N notas em uma única chamada MCP (ADR-076 D-6).
 *
 * A importação em lote usa o modo `notes[]` de `memory_write_note`: o
 * backend grava todas as notas em UMA transação pelo writer transacional
 * e depois as indexa. Isso é o que torna a importação de centenas de
 * arquivos impraticávelmente mais barata do que uma chamada por nota.
 */
export function useWriteNotesBatch() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (variables: {
      notes: BatchNoteVariables[]
      repository?: string
    }) =>
      callTool<BatchWriteResult>(
        "memory_write_note",
        {
          notes: variables.notes.map((note) => ({
            path: note.path,
            ...(note.title ? { title: note.title } : {}),
            content: note.content,
            ...(note.tags && note.tags.length > 0 ? { tags: note.tags } : {}),
            ...(note.noteType ? { note_type: note.noteType } : {}),
            ...(note.format ? { format: note.format } : {}),
            overwrite: note.overwrite ?? false,
          })),
          ...(variables.repository ? { repository: variables.repository } : {}),
        },
        batchWriteSchema
      ),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["files"] })
      void queryClient.invalidateQueries({ queryKey: queryKeys.graph })
    },
  })
}
