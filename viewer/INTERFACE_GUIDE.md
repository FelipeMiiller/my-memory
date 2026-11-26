# Guia da Interface Web (Viewer Dashboard)

Este arquivo é um espelho de referência para desenvolvimento e redesign de UI.  
O documento mestre detalhado encontra-se em **[`docs/VIEWER_INTERFACE_GUIDE.md`](../docs/VIEWER_INTERFACE_GUIDE.md)**.

Consulte-o para obter a especificação completa de:
- Rotas (`/`, `/graph`, `/notes`, `/drift`, `/code`)
- Layout global, Sidebar shadcn e Topbar com alternador de repositórios ("Cérebro" vs "Repositório")
- Editor FrankMD-style com Split View, Toolbar e Live Preview com wikilinks
- Modal de Configurações protegido por PIN mestre para GitHub PAT (Obsidian Git)
- Estado no Zustand (`viewer-store`, `auth-store`) e Server State no TanStack Query (`queries.ts`)
- Restrição de componentes: a pasta `src/components/ui/` é intocável (oficial shadcn/ui).
- Orçamento de bundle: $\le 160$ kB gzip -9 (`163.840` bytes).
