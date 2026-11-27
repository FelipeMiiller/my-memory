import * as React from "react"
import { AlertCircle, Check, Lock, Save, ShieldCheck, Sparkles, X } from "lucide-react"
import { useAuthStore } from "@/store/auth-store"
import { useCortexConfig, useUpdateCortexConfig, type AutonomyMode } from "@/lib/cortex-client"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"

interface SettingsDialogProps {
  open: boolean
  onClose: () => void
}

const C_CARD = "rounded-lg border border-border bg-muted/20 p-3.5 space-y-2.5"
const C_SELECT = "w-full rounded-md border border-input bg-background px-2.5 py-1.5 text-xs outline-none"

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <label className="block text-[11px] text-muted-foreground mb-1">{label}</label>
      {children}
    </div>
  )
}

export function SettingsDialog({ open, onClose }: SettingsDialogProps) {
  if (!open) return null
  return <SettingsDialogContent onClose={onClose} />
}

function SettingsDialogContent({ onClose }: { onClose: () => void }) {
  const { isAuthenticated, settings, login, logout, setAdminPin, updateSettings } = useAuthStore()
  const [inputPin, setInputPin] = React.useState("")
  const [pinError, setPinError] = React.useState(false)

  const [githubRepo, setGithubRepo] = React.useState(settings.githubRepo)
  const [githubToken, setGithubToken] = React.useState(settings.githubToken)
  const [githubBranch, setGithubBranch] = React.useState(settings.githubBranch)
  const [autoSync, setAutoSync] = React.useState(settings.autoSync)
  const [mcpUrl, setMcpUrl] = React.useState(
    () => window.localStorage?.getItem("cortex_mcp_url") || "http://localhost:8080"
  )
  const [newPin, setNewPin] = React.useState("")
  const [saveSuccess, setSaveSuccess] = React.useState(false)
  const [configError, setConfigError] = React.useState<string | null>(null)

  const cortexConfig = useCortexConfig()
  const updateCortexConfig = useUpdateCortexConfig()
  const [autonomyDraft, setAutonomyDraft] = React.useState<AutonomyMode | null>(null)
  const [llmProviderDraft, setLlmProviderDraft] = React.useState<string | null>(null)
  const [llmBaseUrlDraft, setLlmBaseUrlDraft] = React.useState<string | null>(null)
  const [llmModelDraft, setLlmModelDraft] = React.useState<string | null>(null)
  const [llmApiKey, setLlmApiKey] = React.useState("")
  const [clearApiKey, setClearApiKey] = React.useState(false)

  const autonomy: AutonomyMode = autonomyDraft ?? cortexConfig.data?.autonomy ?? "confirmation"
  const llmProvider = llmProviderDraft ?? cortexConfig.data?.llm_provider ?? "builtin"
  const llmBaseUrl = llmBaseUrlDraft ?? cortexConfig.data?.llm_base_url ?? ""
  const llmModel = llmModelDraft ?? cortexConfig.data?.llm_model ?? ""
  const hasActiveKey = !clearApiKey && Boolean(cortexConfig.data?.has_api_key)

  function handleLogin(e: React.FormEvent) {
    e.preventDefault()
    if (login(inputPin)) {
      setPinError(false)
      setInputPin("")
    } else {
      setPinError(true)
    }
  }

  async function handleSave(e: React.FormEvent) {
    e.preventDefault()
    setConfigError(null)
    window.localStorage?.setItem("cortex_mcp_url", mcpUrl.trim().replace(/\/+$/, ""))
    updateSettings({ githubRepo, githubToken, githubBranch, autoSync })
    if (newPin.trim()) {
      setAdminPin(newPin.trim())
      setNewPin("")
    }
    try {
      await updateCortexConfig.mutateAsync({
        autonomy,
        autonomy_mode: autonomy,
        llm_provider: llmProvider,
        llm_base_url: llmBaseUrl.trim(),
        llm_model: llmModel.trim(),
        ...(llmApiKey.trim() ? { llm_api_key: llmApiKey.trim() } : {}),
        ...(clearApiKey ? { clear_api_key: true } : {}),
      })
      setLlmApiKey("")
      setClearApiKey(false)
    } catch (err) {
      setConfigError(err instanceof Error ? err.message : String(err))
    }
    setSaveSuccess(true)
    setTimeout(() => setSaveSuccess(false), 3000)
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-background/80 backdrop-blur-xs p-4 animate-in fade-in-0">
      <div className="relative w-full max-w-lg rounded-xl border border-border bg-card p-6 shadow-xl text-card-foreground">
        <button
          type="button"
          onClick={onClose}
          className="absolute top-4 right-4 rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground cursor-pointer"
          title="Fechar"
        >
          <X className="h-4 w-4" />
        </button>

        {!isAuthenticated ? (
          <div className="space-y-4">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10 text-primary">
                <Lock className="h-5 w-5" />
              </div>
              <div>
                <h3 className="text-base font-semibold tracking-tight">Configurações do Cérebro</h3>
                <p className="text-xs text-muted-foreground">
                  Acesso Restrito: gerenciar credenciais do Cérebro e GitHub.
                </p>
              </div>
            </div>

            <form onSubmit={handleLogin} className="space-y-4 pt-2">
              <div>
                <label className="block text-xs font-medium text-foreground mb-1.5">
                  PIN ou Senha de Acesso
                </label>
                <Input
                  type="password"
                  value={inputPin}
                  onChange={(e) => {
                    setInputPin(e.target.value)
                    setPinError(false)
                  }}
                  placeholder="Digite o PIN de acesso..."
                  className="text-xs"
                  autoFocus
                />
                {pinError && (
                  <p className="mt-1.5 flex items-center gap-1 text-xs text-destructive">
                    <AlertCircle className="h-3.5 w-3.5" />
                    PIN incorreto. Tente novamente.
                  </p>
                )}
                <p className="mt-1.5 text-[11px] text-muted-foreground">
                  Dica de primeiro acesso: PIN padrão é{" "}
                  <span className="font-mono font-semibold">1234</span>
                </p>
              </div>

              <div className="flex justify-end gap-2 pt-2">
                <Button type="button" variant="outline" size="sm" onClick={onClose}>
                  Cancelar
                </Button>
                <Button type="submit" size="sm">
                  Acessar Configurações
                </Button>
              </div>
            </form>
          </div>
        ) : (
          <form onSubmit={handleSave} className="space-y-4">
            <div className="flex items-center justify-between border-b border-border pb-3">
              <div className="flex items-center gap-2.5">
                <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-emerald-500/10 text-emerald-500">
                  <ShieldCheck className="h-5 w-5" />
                </div>
                <div>
                  <h3 className="text-sm font-semibold tracking-tight">
                    Configurações do Cérebro & GitHub
                  </h3>
                  <Badge
                    variant="secondary"
                    className="text-[10px] mt-0.5 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20"
                  >
                    Autenticado como Administrador
                  </Badge>
                </div>
              </div>
              <Button type="button" variant="outline" size="sm" onClick={logout} className="text-xs h-7">
                Bloquear e Sair
              </Button>
            </div>

            {saveSuccess && (
              <div className="flex items-center gap-2 rounded-lg bg-emerald-500/10 border border-emerald-500/20 p-2.5 text-xs text-emerald-600 dark:text-emerald-400">
                <Check className="h-4 w-4 shrink-0" />
                Configurações do Cérebro salvas com sucesso!
              </div>
            )}
            {configError && (
              <p className="text-[11px] text-amber-400">Aviso ao sincronizar com MCP: {configError}</p>
            )}

            <div className="space-y-3 max-h-[60vh] overflow-y-auto pr-1">
              <div className={C_CARD}>
                <div className="text-xs font-semibold text-foreground">
                  Sincronização com GitHub (Padrão Obsidian Git)
                </div>
                <Field label="URL do Repositório (HTTPS / Git)">
                  <Input
                    value={githubRepo}
                    onChange={(e) => setGithubRepo(e.target.value)}
                    placeholder="https://github.com/usuario/cerebro.git"
                    className="font-mono text-xs"
                  />
                </Field>
                <Field label="GitHub Personal Access Token (Fine-Grained PAT)">
                  <Input
                    type="password"
                    value={githubToken}
                    onChange={(e) => setGithubToken(e.target.value)}
                    placeholder="github_pat_..."
                    className="font-mono text-xs"
                  />
                </Field>
                <div className="grid grid-cols-2 gap-3">
                  <Field label="Branch Padrão">
                    <Input
                      value={githubBranch}
                      onChange={(e) => setGithubBranch(e.target.value)}
                      placeholder="main"
                      className="font-mono text-xs"
                    />
                  </Field>
                  <div className="flex flex-col justify-end">
                    <label className="flex items-center gap-2 text-xs cursor-pointer select-none">
                      <input
                        type="checkbox"
                        checked={autoSync}
                        onChange={(e) => setAutoSync(e.target.checked)}
                        className="rounded border-border accent-primary h-4 w-4"
                      />
                      <span>Auto-sync ao salvar notas</span>
                    </label>
                  </div>
                </div>
              </div>

              <div className={C_CARD}>
                <div className="flex items-center justify-between text-xs font-semibold text-foreground">
                  <span className="flex items-center gap-1.5">
                    <Sparkles className="h-3.5 w-3.5 text-emerald-500" />
                    Conexão MCP & Local-First
                  </span>
                  <Badge variant="secondary" className="font-mono text-[10px]">
                    Local-First
                  </Badge>
                </div>
                <Field label="URL Base do Servidor MCP">
                  <Input
                    value={mcpUrl}
                    onChange={(e) => setMcpUrl(e.target.value)}
                    placeholder="http://localhost:8080"
                    className="font-mono text-xs"
                  />
                </Field>
              </div>

              <div className={C_CARD}>
                <div className="text-xs font-semibold text-foreground">
                  Autonomia do Cortex & Provedor LLM (Banco de Dados)
                </div>
                <div className="grid grid-cols-2 gap-3">
                  <Field label="Autonomia do Cortex">
                    <select
                      aria-label="Autonomia do Cortex"
                      value={autonomy}
                      onChange={(e) => setAutonomyDraft(e.target.value as AutonomyMode)}
                      className={C_SELECT}
                    >
                      <option value="assisted">Assistido (assisted)</option>
                      <option value="confirmation">Confirmação (confirmation)</option>
                      <option value="autonomous">Autônomo (autonomous)</option>
                    </select>
                  </Field>
                  <Field label="Provedor LLM">
                    <select
                      aria-label="Provedor LLM"
                      value={llmProvider}
                      onChange={(e) => setLlmProviderDraft(e.target.value)}
                      className={C_SELECT}
                    >
                      <option value="builtin">Builtin (MCP / ONNX)</option>
                      <option value="openai">OpenAI</option>
                      <option value="ollama">Ollama</option>
                      <option value="custom">Custom</option>
                    </select>
                  </Field>
                </div>
                <div className="grid grid-cols-2 gap-3">
                  <Field label="URL Base LLM">
                    <Input
                      aria-label="URL Base LLM"
                      value={llmBaseUrl}
                      onChange={(e) => setLlmBaseUrlDraft(e.target.value)}
                      placeholder="https://api.openai.com/v1"
                      className="font-mono text-xs"
                    />
                  </Field>
                  <Field label="Modelo LLM">
                    <Input
                      aria-label="Modelo LLM"
                      value={llmModel}
                      onChange={(e) => setLlmModelDraft(e.target.value)}
                      placeholder="gpt-4o-mini / llama3.1"
                      className="font-mono text-xs"
                    />
                  </Field>
                </div>
                <div className="space-y-1.5">
                  <div className="flex items-center justify-between gap-2">
                    <label className="block text-[11px] text-muted-foreground">
                      API Key LLM (somente escrita)
                    </label>
                    {hasActiveKey && (
                      <div className="flex items-center gap-1.5">
                        <Badge variant="secondary" className="font-mono text-[10px]">
                          Chave ativa: {cortexConfig.data?.llm_api_key_masked || "***"}
                        </Badge>
                        <Button
                          type="button"
                          size="xs"
                          variant="outline"
                          onClick={() => {
                            setClearApiKey(true)
                            setLlmApiKey("")
                          }}
                          className="h-5 px-1.5 text-[10px]"
                        >
                          Limpar chave
                        </Button>
                      </div>
                    )}
                    {clearApiKey && (
                      <span className="text-[10px] text-amber-400">
                        Chave será removida ao salvar
                      </span>
                    )}
                  </div>
                  <Input
                    type="password"
                    aria-label="API Key LLM"
                    value={llmApiKey}
                    onChange={(e) => {
                      setLlmApiKey(e.target.value)
                      if (e.target.value) setClearApiKey(false)
                    }}
                    placeholder="sk-... (nunca pré-preenchida)"
                    className="font-mono text-xs"
                  />
                </div>
              </div>

              <div className="space-y-1.5 pt-1">
                <label className="block text-xs font-medium text-foreground">
                  Alterar PIN Mestre de Acesso (Opcional)
                </label>
                <Input
                  type="password"
                  value={newPin}
                  onChange={(e) => setNewPin(e.target.value)}
                  placeholder="Novo PIN para proteger as configurações..."
                  className="text-xs"
                />
              </div>
            </div>

            <div className="flex justify-end gap-2 border-t border-border pt-3">
              <Button type="button" variant="outline" size="sm" onClick={onClose}>
                Fechar
              </Button>
              <Button type="submit" size="sm">
                <Save className="h-3.5 w-3.5 mr-1" />
                Salvar Configurações
              </Button>
            </div>
          </form>
        )}
      </div>
    </div>
  )
}
