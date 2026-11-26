import * as React from "react"
import {
  Lock,
  Unlock,
  Key,
  GitBranch,
  FolderGit2,
  Save,
  CheckCircle2,
  AlertCircle,
  X,
  ShieldCheck,
  Radio,
} from "lucide-react"
import { useAuthStore } from "@/store/auth-store"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"

interface SettingsDialogProps {
  open: boolean
  onClose: () => void
}

export function SettingsDialog({ open, onClose }: SettingsDialogProps) {
  const {
    isAuthenticated,
    settings,
    login,
    logout,
    setAdminPin,
    updateSettings,
  } = useAuthStore()

  const [inputPin, setInputPin] = React.useState("")
  const [pinError, setPinError] = React.useState(false)

  // Form states
  const [githubRepo, setGithubRepo] = React.useState(settings.githubRepo)
  const [githubToken, setGithubToken] = React.useState(settings.githubToken)
  const [githubBranch, setGithubBranch] = React.useState(settings.githubBranch)
  const [autoSync, setAutoSync] = React.useState(settings.autoSync)
  const [mcpUrl, setMcpUrl] = React.useState(
    () => window.localStorage?.getItem("cortex_mcp_url") || "http://localhost:8080"
  )
  const [newPin, setNewPin] = React.useState("")
  const [saveSuccess, setSaveSuccess] = React.useState(false)

  // Reseta estados locais ao abrir
  React.useEffect(() => {
    if (open) {
      setGithubRepo(settings.githubRepo)
      setGithubToken(settings.githubToken)
      setGithubBranch(settings.githubBranch)
      setAutoSync(settings.autoSync)
      setMcpUrl(window.localStorage?.getItem("cortex_mcp_url") || "http://localhost:8080")
      setPinError(false)
      setSaveSuccess(false)
    }
  }, [open, settings])

  if (!open) return null

  function handleLogin(e: React.FormEvent) {
    e.preventDefault()
    const ok = login(inputPin)
    if (ok) {
      setPinError(false)
      setInputPin("")
    } else {
      setPinError(true)
    }
  }

  function handleSave(e: React.FormEvent) {
    e.preventDefault()
    window.localStorage?.setItem("cortex_mcp_url", mcpUrl.trim().replace(/\/+$/, ""))
    updateSettings({
      githubRepo,
      githubToken,
      githubBranch,
      autoSync,
    })
    if (newPin.trim()) {
      setAdminPin(newPin.trim())
      setNewPin("")
    }
    setSaveSuccess(true)
    setTimeout(() => setSaveSuccess(false), 3000)
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-background/80 backdrop-blur-xs p-4 animate-in fade-in-0">
      <div className="relative w-full max-w-lg rounded-xl border border-border bg-card p-6 shadow-xl text-card-foreground">
        {/* Botão Fechar */}
        <button
          type="button"
          onClick={onClose}
          className="absolute top-4 right-4 rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground cursor-pointer"
          title="Fechar"
        >
          <X className="h-4 w-4" />
        </button>

        {!isAuthenticated ? (
          /* TELA DE AUTENTICAÇÃO / LOGIN */
          <div className="space-y-4">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10 text-primary">
                <Lock className="h-5 w-5" />
              </div>
              <div>
                <h3 className="text-base font-semibold tracking-tight">
                  Configurações do Cérebro
                </h3>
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
                <div className="relative">
                  <Key className="absolute left-3 top-2 h-4 w-4 text-muted-foreground" />
                  <Input
                    type="password"
                    value={inputPin}
                    onChange={(e) => {
                      setInputPin(e.target.value)
                      setPinError(false)
                    }}
                    placeholder="Digite o PIN de acesso..."
                    className="pl-9 text-xs"
                    autoFocus
                  />
                </div>
                {pinError && (
                  <p className="mt-1.5 flex items-center gap-1 text-xs text-destructive">
                    <AlertCircle className="h-3.5 w-3.5" />
                    PIN incorreto. Tente novamente.
                  </p>
                )}
                <p className="mt-1.5 text-[11px] text-muted-foreground">
                  Dica de primeiro acesso: PIN padrão é <span className="font-mono font-semibold">1234</span>
                </p>
              </div>

              <div className="flex justify-end gap-2 pt-2">
                <Button type="button" variant="outline" size="sm" onClick={onClose}>
                  Cancelar
                </Button>
                <Button type="submit" size="sm">
                  <Unlock className="h-3.5 w-3.5 mr-1" />
                  Acessar Configurações
                </Button>
              </div>
            </form>
          </div>
        ) : (
          /* TELA DE CONFIGURAÇÕES AUTENTICADA */
          <form onSubmit={handleSave} className="space-y-5">
            <div className="flex items-center justify-between border-b border-border pb-3">
              <div className="flex items-center gap-2.5">
                <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-emerald-500/10 text-emerald-500">
                  <ShieldCheck className="h-5 w-5" />
                </div>
                <div>
                  <h3 className="text-sm font-semibold tracking-tight">
                    Configurações do Cérebro & GitHub
                  </h3>
                  <Badge variant="secondary" className="text-[10px] mt-0.5 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20">
                    Autenticado como Administrador
                  </Badge>
                </div>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={logout}
                className="text-xs h-7"
              >
                Bloquear
              </Button>
            </div>

            {saveSuccess && (
              <div className="flex items-center gap-2 rounded-lg bg-emerald-500/10 border border-emerald-500/20 p-2.5 text-xs text-emerald-600 dark:text-emerald-400">
                <CheckCircle2 className="h-4 w-4 shrink-0" />
                Configurações do Cérebro salvas com sucesso!
              </div>
            )}

            <div className="space-y-4 max-h-[60vh] overflow-y-auto pr-1">
              {/* Repositório GitHub */}
              <div className="space-y-3 rounded-lg border border-border bg-muted/20 p-3.5">
                <div className="flex items-center gap-2 text-xs font-semibold text-foreground">
                  <FolderGit2 className="h-4 w-4" />
                  Sincronização com GitHub (Padrão Obsidian Git)
                </div>

                <div>
                  <label className="block text-[11px] text-muted-foreground mb-1">
                    URL do Repositório (HTTPS / Git)
                  </label>
                  <Input
                    value={githubRepo}
                    onChange={(e) => setGithubRepo(e.target.value)}
                    placeholder="https://github.com/usuario/cerebro.git"
                    className="font-mono text-xs"
                  />
                </div>

                <div>
                  <label className="block text-[11px] text-muted-foreground mb-1">
                    GitHub Personal Access Token (Fine-Grained PAT)
                  </label>
                  <Input
                    type="password"
                    value={githubToken}
                    onChange={(e) => setGithubToken(e.target.value)}
                    placeholder="github_pat_..."
                    className="font-mono text-xs"
                  />
                  <p className="mt-1 text-[10px] text-muted-foreground">
                    Permissões recomendadas: <span className="font-semibold text-foreground">Contents: Read and write</span> no repositório do cérebro.
                  </p>
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <label className="block text-[11px] text-muted-foreground mb-1">
                      Branch Padrão
                    </label>
                    <div className="flex items-center gap-1.5">
                      <GitBranch className="h-3.5 w-3.5 text-muted-foreground shrink-0" />
                      <Input
                        value={githubBranch}
                        onChange={(e) => setGithubBranch(e.target.value)}
                        placeholder="main"
                        className="font-mono text-xs"
                      />
                    </div>
                  </div>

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

              {/* Status MCP */}
              <div className="rounded-lg border border-border bg-muted/20 p-3.5 space-y-2">
                <div className="flex items-center justify-between text-xs font-semibold text-foreground">
                  <span className="flex items-center gap-1.5">
                    <Radio className="h-3.5 w-3.5 text-emerald-500" />
                    Conexão & Permissões MCP
                  </span>
                  <Badge variant="secondary" className="font-mono text-[10px] bg-emerald-500/10 text-emerald-400 border-emerald-500/20">
                    Escrita & Leitura (Local-First)
                  </Badge>
                </div>
                <div>
                  <label className="block text-[11px] text-muted-foreground mb-1">
                    URL Base do Servidor MCP (Daemon Go / WSL2)
                  </label>
                  <Input
                    value={mcpUrl}
                    onChange={(e) => setMcpUrl(e.target.value)}
                    placeholder="http://localhost:8080"
                    className="font-mono text-xs"
                  />
                </div>
                <p className="text-[11px] text-muted-foreground leading-relaxed">
                  O MCP grava diretamente no disco local com reindexação cirúrgica no PostgreSQL (pgvector).
                </p>
              </div>

              {/* Alterar PIN */}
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
