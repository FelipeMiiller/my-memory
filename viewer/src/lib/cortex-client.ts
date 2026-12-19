import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { mcpUrl } from "./mcp-client"

/**
 * Cliente HTTP tipado para os endpoints REST do agente Cortex (`/api/cortex/*`).
 *
 * Toda requisição envia `X-Cortex-Client: chrome-extension` para identificação
 * pelo CORS e auditoria do backend Go (`internal/mcp/http_server.go`).
 */

export type AutonomyMode = "assisted" | "confirmation" | "autonomous"
export type MemoryLayer = "user" | "task" | "context" | "operational"
export type TaskStatus = "planning" | "running" | "paused" | "completed" | "cancelled"
export type TaskActionType = "pause" | "resume" | "cancel" | "approve_step" | "reject_step"

export interface CortexMessage {
  id: string
  role: string
  content: string
  sanitized_context?: string
  created_at: string
}

export interface CortexSession {
  id: string
  title: string
  domain?: string
  url?: string
  archived?: boolean
  messages?: CortexMessage[]
  created_at: string
  updated_at: string
}

export interface CortexTaskStep {
  id: string
  title: string
  status: string
  tool_name?: string
  result?: string
}

export interface CortexTask {
  id: string
  session_id?: string
  title: string
  status: TaskStatus
  steps: CortexTaskStep[]
  current_step: number
  created_at: string
  updated_at: string
}

export interface CortexMemoryEntry {
  id: string
  layer: MemoryLayer
  key: string
  content: string
  metadata?: Record<string, unknown>
  domain?: string
  created_at: string
  updated_at: string
}

export interface CortexSkill {
  id: string
  name: string
  domains: string[]
  description: string
  enabled: boolean
  path: string
}

export interface CortexConfig {
  autonomy: AutonomyMode
  autonomy_mode: AutonomyMode
  playwright_enabled: boolean
  model?: string
  llm_provider: string
  llm_base_url: string
  llm_model: string
  llm_api_key_masked?: string
  has_api_key: boolean
  allowed_domains: string[]
  blocked_domains: string[]
  updated_at: string
}

export interface UpdateCortexConfigPayload {
  autonomy?: AutonomyMode
  autonomy_mode?: AutonomyMode
  playwright_enabled?: boolean
  model?: string
  llm_provider?: string
  llm_base_url?: string
  llm_model?: string
  llm_api_key?: string
  clear_api_key?: boolean
  allowed_domains?: string[]
  blocked_domains?: string[]
}

export interface CortexChatRequest {
  session_id?: string
  message: string
  page_context?: unknown
  autonomy?: AutonomyMode
  autonomy_mode?: AutonomyMode
  repository?: string
  skill?: string
}

export interface CortexChatToolCall {
  tool: string
  params?: Record<string, unknown>
  status: "executing" | "done" | "error" | string
  result_summary?: string
}

export interface CortexChatProposal {
  id?: string
  repository?: string
  path: string
  target_files?: string[]
  category: string
  tags: string[]
  summary: string
  body: string
  status?: string
  /** URL de origem da captura — vai para o frontmatter (ADR-075 D-4). */
  source?: string
  /** Instante da captura (ISO-8601). */
  captured_at?: string
}

export interface CortexChatResponse {
  session_id: string
  message_id: string
  reply: string
  autonomy: AutonomyMode
  autonomy_mode?: AutonomyMode
  sanitized_context?: string
  tool_calls?: CortexChatToolCall[]
  proposal?: CortexChatProposal
}

export interface CortexProposal {
  id: string
  repository: string
  target_files: string[]
  target_path?: string
  operation: string
  title?: string
  heading?: string
  content: string
  status: string
  created_at: string
}

export interface NoteSummaryItem {
  path: string
  title: string
  tags?: string[]
  size: number
  mtime: number
}

export interface VaultTagItem {
  tag: string
  key: string
  count: number
}

export interface NotesSummaryResponse {
  total_notes: number
  total_tags: number
  notes: NoteSummaryItem[]
  tags: VaultTagItem[]
}

export interface WikilinkSuggestion {
  path: string
  title: string
  label: string
}

export interface NotesTagsResponse {
  path: string
  tags: VaultTagItem[]
  backlinks: Array<{
    id: string
    path: string
    title: string
    mtime: number
    size: number
  }>
}

const CORTEX_HEADERS: Record<string, string> = {
  "Content-Type": "application/json",
  Accept: "application/json",
  "X-Cortex-Client": "chrome-extension",
}

async function cortexFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(mcpUrl(path), {
    ...init,
    headers: {
      ...CORTEX_HEADERS,
      ...(init?.headers as Record<string, string> | undefined),
    },
  })

  if (!response.ok) {
    let errText = `${response.status} ${response.statusText}`
    try {
      const body = (await response.json()) as { error?: string }
      if (body?.error) errText = body.error
    } catch {
      // ignora erro ao parsear corpo de erro
    }
    throw new Error(errText)
  }

  return (await response.json()) as T
}

export function cortexChat(payload: CortexChatRequest): Promise<CortexChatResponse> {
  return cortexFetch<CortexChatResponse>("/api/cortex/chat", {
    method: "POST",
    body: JSON.stringify(payload),
  })
}

export async function listCortexSessions(includeArchived = true): Promise<CortexSession[]> {
  const qs = includeArchived ? "" : "?include_archived=false"
  const res = await cortexFetch<{ sessions: CortexSession[] }>(`/api/cortex/sessions${qs}`)
  return res.sessions ?? []
}

export function createCortexSession(
  title?: string,
  opts?: { domain?: string; url?: string }
): Promise<CortexSession> {
  return cortexFetch<CortexSession>("/api/cortex/sessions", {
    method: "POST",
    body: JSON.stringify({ action: "create", title, ...opts }),
  })
}

export function renameCortexSession(id: string, title: string): Promise<CortexSession> {
  return cortexFetch<CortexSession>("/api/cortex/sessions", {
    method: "POST",
    body: JSON.stringify({ action: "rename", id, title }),
  })
}

export function archiveCortexSession(id: string, archived = true): Promise<CortexSession> {
  return cortexFetch<CortexSession>("/api/cortex/sessions", {
    method: "POST",
    body: JSON.stringify({ action: "archive", id, archived }),
  })
}

export function deleteCortexSession(id: string): Promise<{ deleted: boolean; id: string }> {
  return cortexFetch<{ deleted: boolean; id: string }>(
    `/api/cortex/sessions?id=${encodeURIComponent(id)}`,
    { method: "DELETE" }
  )
}

export async function listCortexTasks(sessionId?: string): Promise<CortexTask[]> {
  const qs = sessionId ? `?session_id=${encodeURIComponent(sessionId)}` : ""
  const res = await cortexFetch<{ tasks: CortexTask[] }>(`/api/cortex/tasks${qs}`)
  return res.tasks ?? []
}

export function createCortexTask(payload: {
  session_id?: string
  title: string
  status?: TaskStatus
  steps?: Array<Partial<CortexTaskStep> & { title: string }>
}): Promise<CortexTask> {
  return cortexFetch<CortexTask>("/api/cortex/tasks", {
    method: "POST",
    body: JSON.stringify(payload),
  })
}

export function performCortexTaskAction(payload: {
  task_id: string
  action: TaskActionType
  step_id?: string
}): Promise<CortexTask> {
  return cortexFetch<CortexTask>("/api/cortex/tasks/action", {
    method: "POST",
    body: JSON.stringify(payload),
  })
}

export async function listCortexMemory(
  layer?: MemoryLayer
): Promise<{ entries: CortexMemoryEntry[]; layers: MemoryLayer[] }> {
  const qs = layer ? `?layer=${encodeURIComponent(layer)}` : ""
  return cortexFetch(`/api/cortex/memory${qs}`)
}

export function upsertCortexMemory(payload: {
  id?: string
  layer: MemoryLayer
  key: string
  content: string
  metadata?: Record<string, unknown>
}): Promise<CortexMemoryEntry> {
  return cortexFetch<CortexMemoryEntry>("/api/cortex/memory", {
    method: "POST",
    body: JSON.stringify(payload),
  })
}

export function deleteCortexMemory(id: string): Promise<{ deleted: boolean; id: string }> {
  return cortexFetch<{ deleted: boolean; id: string }>(
    `/api/cortex/memory?id=${encodeURIComponent(id)}`,
    { method: "DELETE" }
  )
}

export async function listCortexSkills(): Promise<CortexSkill[]> {
  const res = await cortexFetch<{ skills: CortexSkill[] }>("/api/cortex/skills")
  return res.skills ?? []
}

export function getCortexConfig(): Promise<CortexConfig> {
  return cortexFetch<CortexConfig>("/api/cortex/config")
}

export function updateCortexConfig(
  payload: UpdateCortexConfigPayload
): Promise<CortexConfig> {
  return cortexFetch<CortexConfig>("/api/cortex/config", {
    method: "PUT",
    body: JSON.stringify(payload),
  })
}

export async function cortexProposals(
  repository?: string,
  status?: string
): Promise<CortexProposal[]> {
  const params = new URLSearchParams()
  if (repository) params.set("repository", repository)
  if (status) params.set("status", status)
  const qs = params.toString()
  const res = await cortexFetch<{ proposals: CortexProposal[] }>(
    `/api/cortex/proposals${qs ? `?${qs}` : ""}`
  )
  return res.proposals ?? []
}

export function updateCortexProposalStatus(
  id: string,
  status: string
): Promise<{ updated: boolean; id: string; status: string }> {
  return cortexFetch("/api/cortex/proposals", {
    method: "PATCH",
    body: JSON.stringify({ id, status }),
  })
}

export function getNotesSummary(
  repository?: string,
  folder?: string
): Promise<NotesSummaryResponse> {
  const params = new URLSearchParams()
  if (repository) params.set("repository", repository)
  if (folder) params.set("folder", folder)
  const qs = params.toString()
  return cortexFetch<NotesSummaryResponse>(`/api/cortex/notes/summary${qs ? `?${qs}` : ""}`)
}

export async function searchWikilinks(
  query: string,
  repository?: string
): Promise<WikilinkSuggestion[]> {
  const params = new URLSearchParams({ q: query })
  if (repository) params.set("repository", repository)
  const res = await cortexFetch<{ suggestions: WikilinkSuggestion[] }>(
    `/api/cortex/notes/wikilinks?${params.toString()}`
  )
  return res.suggestions ?? []
}

export function getNoteTagsAndBacklinks(
  path: string,
  tag?: string,
  repository?: string
): Promise<NotesTagsResponse> {
  const params = new URLSearchParams()
  if (path) params.set("path", path)
  if (tag) params.set("tag", tag)
  if (repository) params.set("repository", repository)
  return cortexFetch<NotesTagsResponse>(`/api/cortex/notes/tags?${params.toString()}`)
}

export function addNoteTag(payload: {
  path: string
  tag: string
}): Promise<{ path: string; tag: string; key: string; tags: string[] }> {
  return cortexFetch("/api/cortex/notes/tags", {
    method: "POST",
    body: JSON.stringify(payload),
  })
}

/* -------------------------------------------------------------------------- */
/* Hooks React Query para o Cortex                                            */
/* -------------------------------------------------------------------------- */

export const cortexKeys = {
  config: ["cortex", "config"] as const,
  skills: ["cortex", "skills"] as const,
  sessions: ["cortex", "sessions"] as const,
  tasks: (sessionId?: string) => ["cortex", "tasks", sessionId ?? "all"] as const,
  memory: (layer?: MemoryLayer) => ["cortex", "memory", layer ?? "all"] as const,
  proposals: (repo?: string, status?: string) =>
    ["cortex", "proposals", repo ?? "", status ?? ""] as const,
  notesSummary: (repo?: string, folder?: string) =>
    ["cortex", "notes", "summary", repo ?? "", folder ?? ""] as const,
  wikilinks: (query: string, repo?: string) =>
    ["cortex", "notes", "wikilinks", query, repo ?? ""] as const,
  noteTags: (path: string, tag?: string, repo?: string) =>
    ["cortex", "notes", "tags", path, tag ?? "", repo ?? ""] as const,
}

export function useCortexConfig() {
  return useQuery({
    queryKey: cortexKeys.config,
    queryFn: getCortexConfig,
    staleTime: 15_000,
    retry: 1,
  })
}

export function useUpdateCortexConfig() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: updateCortexConfig,
    onSuccess: (cfg) => {
      qc.setQueryData(cortexKeys.config, cfg)
    },
  })
}

export function useCortexSkills() {
  return useQuery({
    queryKey: cortexKeys.skills,
    queryFn: listCortexSkills,
    staleTime: 60_000,
    retry: 1,
  })
}

export function useCortexSessions(includeArchived = true) {
  return useQuery({
    queryKey: cortexKeys.sessions,
    queryFn: () => listCortexSessions(includeArchived),
    staleTime: 15_000,
    retry: 1,
  })
}

export function useCortexTasks(sessionId?: string) {
  return useQuery({
    queryKey: cortexKeys.tasks(sessionId),
    queryFn: () => listCortexTasks(sessionId),
    staleTime: 5_000,
    retry: 1,
  })
}

export function useCortexTaskAction() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: performCortexTaskAction,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["cortex", "tasks"] })
    },
  })
}

export function useCortexMemory(layer?: MemoryLayer) {
  return useQuery({
    queryKey: cortexKeys.memory(layer),
    queryFn: () => listCortexMemory(layer),
    staleTime: 15_000,
    retry: 1,
  })
}

export function useNotesSummary(repository?: string, folder?: string) {
  return useQuery({
    queryKey: cortexKeys.notesSummary(repository, folder),
    queryFn: () => getNotesSummary(repository, folder),
    staleTime: 20_000,
    retry: 1,
  })
}

export function useWikilinks(query: string, repository?: string, enabled = true) {
  return useQuery({
    queryKey: cortexKeys.wikilinks(query, repository),
    queryFn: () => searchWikilinks(query, repository),
    enabled,
    staleTime: 10_000,
    retry: 0,
  })
}

export function useNoteTags(path: string, tag?: string, repository?: string) {
  return useQuery({
    queryKey: cortexKeys.noteTags(path, tag, repository),
    queryFn: () => getNoteTagsAndBacklinks(path, tag, repository),
    enabled: path !== "" || Boolean(tag),
    staleTime: 15_000,
    retry: 1,
  })
}

export function useCortexProposals(repository?: string, status?: string) {
  return useQuery({
    queryKey: cortexKeys.proposals(repository, status),
    queryFn: () => cortexProposals(repository, status),
    staleTime: 15_000,
    retry: 1,
  })
}

export function useAddNoteTag() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: addNoteTag,
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ["cortex", "notes", "tags", vars.path] })
      void qc.invalidateQueries({ queryKey: ["cortex", "notes", "summary"] })
    },
  })
}
