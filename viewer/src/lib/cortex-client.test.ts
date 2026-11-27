import { afterEach, describe, expect, it, vi } from "vitest"
import {
  archiveCortexSession,
  cortexChat,
  cortexProposals,
  createCortexSession,
  deleteCortexMemory,
  deleteCortexSession,
  getCortexConfig,
  listCortexMemory,
  listCortexSessions,
  listCortexTasks,
  performCortexTaskAction,
  renameCortexSession,
  updateCortexConfig,
  updateCortexProposalStatus,
  upsertCortexMemory,
} from "./cortex-client"

function okJson(data: unknown, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { "Content-Type": "application/json" },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe("cortex-client", () => {
  it("envia header X-Cortex-Client em cortexChat e propaga erro HTTP estruturado", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        okJson({
          session_id: "sess_1",
          message_id: "msg_1",
          reply: "Resposta",
          autonomy: "confirmation",
          tool_calls: [{ tool: "memory_search", status: "done" }],
        })
      )
      .mockResolvedValueOnce(okJson({ error: "Falha de validação" }, 400))

    vi.stubGlobal("fetch", fetchMock)

    const chat = await cortexChat({ message: "olá", autonomy: "confirmation" })
    expect(chat.session_id).toBe("sess_1")
    expect(chat.tool_calls).toHaveLength(1)

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe("/api/cortex/chat")
    expect(init.method).toBe("POST")
    expect((init.headers as Record<string, string>)["X-Cortex-Client"]).toBe(
      "chrome-extension"
    )

    await expect(cortexChat({ message: "" })).rejects.toThrow("Falha de validação")
  })

  it("lê e atualiza config DB via getCortexConfig e updateCortexConfig", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        okJson({
          autonomy: "confirmation",
          autonomy_mode: "confirmation",
          playwright_enabled: false,
          llm_provider: "openai",
          llm_base_url: "https://api.openai.com/v1",
          llm_model: "gpt-4o-mini",
          llm_api_key_masked: "sk-...1234",
          has_api_key: true,
          allowed_domains: [],
          blocked_domains: [],
          updated_at: "2026-11-27T00:00:00Z",
        })
      )
      .mockResolvedValueOnce(
        okJson({
          autonomy: "autonomous",
          autonomy_mode: "autonomous",
          playwright_enabled: true,
          llm_provider: "ollama",
          llm_base_url: "http://127.0.0.1:11434",
          llm_model: "llama3.1",
          has_api_key: false,
          allowed_domains: [],
          blocked_domains: [],
          updated_at: "2026-11-27T00:01:00Z",
        })
      )
    vi.stubGlobal("fetch", fetchMock)

    const cfg = await getCortexConfig()
    expect(cfg.has_api_key).toBe(true)
    expect(cfg.llm_api_key_masked).toBe("sk-...1234")

    const updated = await updateCortexConfig({
      autonomy: "autonomous",
      llm_provider: "ollama",
      clear_api_key: true,
    })
    expect(updated.autonomy).toBe("autonomous")
    expect(fetchMock.mock.calls[1]?.[1]).toMatchObject({ method: "PUT" })
  })

  it("gerencia sessões (list, create, rename, archive, delete)", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(okJson({ sessions: [{ id: "s1", title: "Sessão 1", archived: false, created_at: "", updated_at: "" }] }))
      .mockResolvedValueOnce(okJson({ id: "s2", title: "Nova", url: "https://ex.com", archived: false, created_at: "", updated_at: "" }, 201))
      .mockResolvedValueOnce(okJson({ id: "s2", title: "Renomeada", archived: false, created_at: "", updated_at: "" }))
      .mockResolvedValueOnce(okJson({ id: "s2", title: "Renomeada", archived: true, created_at: "", updated_at: "" }))
      .mockResolvedValueOnce(okJson({ deleted: true, id: "s2" }))
    vi.stubGlobal("fetch", fetchMock)

    const list = await listCortexSessions(false)
    expect(list).toHaveLength(1)
    expect(fetchMock.mock.calls[0]?.[0]).toBe("/api/cortex/sessions?include_archived=false")

    const created = await createCortexSession("Nova", { url: "https://ex.com" })
    expect(created.id).toBe("s2")

    const renamed = await renameCortexSession("s2", "Renomeada")
    expect(renamed.title).toBe("Renomeada")

    const archived = await archiveCortexSession("s2", true)
    expect(archived.archived).toBe(true)

    const deleted = await deleteCortexSession("s2")
    expect(deleted.deleted).toBe(true)
  })

  it("gerencia tasks, memória de 4 camadas e proposals", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(okJson({ tasks: [{ id: "t1", title: "Task", status: "running", steps: [], current_step: 0, created_at: "", updated_at: "" }] }))
      .mockResolvedValueOnce(okJson({ id: "t1", title: "Task", status: "paused", steps: [], current_step: 0, created_at: "", updated_at: "" }))
      .mockResolvedValueOnce(okJson({ entries: [{ id: "m1", layer: "user", key: "k", content: "v", created_at: "", updated_at: "" }], layers: ["user", "task", "context", "operational"] }))
      .mockResolvedValueOnce(okJson({ id: "m2", layer: "context", key: "k2", content: "v2", created_at: "", updated_at: "" }, 201))
      .mockResolvedValueOnce(okJson({ deleted: true, id: "m2" }))
      .mockResolvedValueOnce(okJson({ proposals: [{ id: "p1", repository: "repo_1", target_files: ["README.md"], operation: "write", content: "...", status: "pending", created_at: "" }] }))
      .mockResolvedValueOnce(okJson({ updated: true, id: "p1", status: "approved" }))
    vi.stubGlobal("fetch", fetchMock)

    const tasks = await listCortexTasks("s1")
    expect(tasks[0]?.id).toBe("t1")
    expect(fetchMock.mock.calls[0]?.[0]).toBe("/api/cortex/tasks?session_id=s1")

    const acted = await performCortexTaskAction({ task_id: "t1", action: "approve_step", step_id: "st1" })
    expect(acted.status).toBe("paused")

    const mem = await listCortexMemory("user")
    expect(mem.entries).toHaveLength(1)
    const up = await upsertCortexMemory({ layer: "context", key: "k2", content: "v2" })
    expect(up.id).toBe("m2")
    const delMem = await deleteCortexMemory("m2")
    expect(delMem.deleted).toBe(true)

    const props = await cortexProposals("repo_1", "pending")
    expect(props).toHaveLength(1)
    expect(fetchMock.mock.calls[5]?.[0]).toBe("/api/cortex/proposals?repository=repo_1&status=pending")

    const patched = await updateCortexProposalStatus("p1", "approved")
    expect(patched.status).toBe("approved")
  })
})
