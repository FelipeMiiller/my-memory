---
title: "Guia de Arquitetura: Acesso a Arquivos do Sistema, Extensão Chrome e Integração WSL"
category: memory
summary: "Soluções de engenharia para transpor a sandbox do navegador, viabilizar acesso ao disco na extensão Chrome e operar com WSL2 no Windows."
tags: [architecture, chrome-extension, wsl, filesystem, mcp, security, sandbox]
---

# Guia de Arquitetura: Acesso a Arquivos do Sistema, Extensão Chrome e Integração WSL

Este documento formaliza as decisões de engenharia e os padrões de integração adotados para transpor a sandbox de segurança de navegadores, viabilizando o acesso a arquivos do sistema operacional e operando com máxima performance em ambientes híbridos **Windows + WSL2**.

---

## 🛡️ 1. O Desafio: A Sandbox de Segurança do Navegador

Tanto páginas web convencionais quanto extensões do Google Chrome (Manifest V3) rodam isoladas em um ambiente de **sandbox de segurança**. Por padrão:
- Não possuem permissão para executar chamadas de sistema arbitrariamente (como `fs.readFile("D:/...")`).
- Não conseguem navegar ou ler pastas locais do disco rígido sem consentimento prévio ou sem um intermediador nativo.

Para que a **Viewer convertida em Extensão Chrome** possa atuar como assistente de conhecimento, interagindo com o cofre de notas (Markdown Obsidian), o grafo e os bancos de dados (SQLite/PostgreSQL), foram consolidadas três estratégias de acesso:

---

## 🏗️ 2. As Três Soluções de Acesso ao Sistema de Arquivos

```
                                  ┌───────────────────────────┐
                                  │   Extensão Google Chrome   │
                                  │   (Side Panel / Full Tab)  │
                                  └─────────────┬─────────────┘
                                                │
                 ┌──────────────────────────────┼──────────────────────────────┐
                 │                              │                              │
        [Estratégia 1 ⭐]              [Estratégia 2]                 [Estratégia 3]
    Servidor MCP Local (Go)       Native Messaging API          File System Access API
     (localhost:8080/sse)         (stdin/stdout com mem.exe)      (window.showDirectoryPicker)
                 │                              │                              │
                 ▼                              ▼                              ▼
    ┌────────────────────────┐    ┌────────────────────────┐    ┌────────────────────────┐
    │ Binário Nativo em Go   │    │ Binário Nativo em Go   │    │ Permissão Concedida    │
    │ Acesso irrestrito a    │    │ Comunicação via JSON   │    │ pelo Navegador para a  │
    │ pastas, Git e Postgres │    │ sem portas de rede     │    │ pasta do cofre         │
    └────────────────────────┘    └────────────────────────┘    └────────────────────────┘
```

### 2.1. Estratégia 1: O Servidor MCP / Daemon Local em Go (Padrão do My-Memory ⭐)
- **Como Funciona:** O binário nativo do My-Memory (`mem.exe` ou `mem` no Linux/WSL) roda em segundo plano servindo uma API HTTP/SSE em `http://localhost:8080/sse` (estabelecido nas [[docs/adr/021-servidor-mcp-com-transporte-http-sse.md|ADR-021]] e [[docs/adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md|ADR-059]]).
- **Papel do Plugin:** O plugin do Chrome atua exclusivamente como cliente visual, disparando chamadas `fetch` ou escutando eventos SSE.
- **Papel do Binário Go:** O binário possui permissões completas do usuário no sistema operacional. Ele lê e grava arquivos Markdown, atualiza o grafo relacional, sincroniza com o Git e calcula vetores.
- **Benefício:** Soberania total, zero dependência de hacks e separação limpa entre interface e persistência.

### 2.2. Estratégia 2: Chrome Native Messaging API
- **Como Funciona:** A API `chrome.runtime.sendNativeMessage` permite que o Chrome inicie e se comunique com um executável registrado no sistema operacional via canais de entrada e saída padrão (`stdin` e `stdout`) usando mensagens codificadas em JSON.
- **Benefício:** Não exige abrir nenhuma porta de rede local (`localhost:8080`). O executável é gerenciado pelo ciclo de vida da extensão.

### 2.3. Estratégia 3: File System Access API do Chrome
- **Como Funciona:** A API moderna do W3C / Chrome permite ao navegador solicitar permissão direta para ler e escrever em uma pasta do computador:
  ```typescript
  // O usuário escolhe a pasta do cofre Obsidian uma única vez:
  const dirHandle = await window.showDirectoryPicker({ mode: "readwrite" });
  
  // A extensão lê e salva notas diretamente:
  const fileHandle = await dirHandle.getFileHandle("minha-nota.md", { create: true });
  const writable = await fileHandle.createWritable();
  await writable.write("# Conteúdo da Nota");
  await writable.close();
  ```
- **Benefício:** Funciona de forma 100% autônoma no navegador mesmo que o servidor local em Go esteja temporariamente desligado.

---

## 🐧 3. A Integração com o WSL2 (Windows Subsystem for Linux)

Um dos cenários mais produtivos e comuns no desenvolvimento moderno é utilizar o **Google Chrome no Windows** enquanto o ambiente de compilação, Docker e repositórios residem dentro do **WSL2 (Linux)**.

### 3.1. Roteamento Transparente de `localhost`
O WSL2 implementa encaminhamento automático de portas para o host Windows. Quando o comando `mem mcp --port 8080` é executado dentro do WSL (ex.: Ubuntu):
- A porta `8080` fica imediatamente acessível no Windows.
- O plugin do Chrome no Windows conecta-se a `http://localhost:8080` sem necessidade de configurações de IP dinâmico ou proxy.

### 3.2. Quem Acessa o Disco? (Performance Máxima em ext4)
No modelo cliente-servidor:
- O **Chrome no Windows** não precisa ler o sistema de arquivos do Linux.
- O **binário `mem` rodando dentro do WSL** manipula os arquivos diretamente no sistema de arquivos nativo do Linux (`/home/usuario/...`), garantindo altíssima velocidade de I/O em disco (ext4), sem os atritos de desempenho de travessia entre sistemas operacionais.

### 3.3. Acesso aos Arquivos do WSL pelo Windows Explorer e Obsidian
Caso o desenvolvedor utilize o Obsidian instalado no Windows para abrir o cofre que reside dentro do WSL:
- O Windows disponibiliza o caminho UNC de rede:
  ```
  \\wsl.localhost\Ubuntu\home\usuario\meu-cerebro\
  ```
- O Obsidian no Windows e a File System Access API do Chrome conseguem navegar e mapear essa pasta normalmente.

### 3.4. Otimização Recomendada: Modo de Rede Espelhada (`mirrored`)
Para sistemas com **Windows 11** e WSL 2.0+, recomenda-se configurar o modo de rede espelhada no arquivo `C:\Users\<SeuUsuario>\.wslconfig`:

```ini
[wsl2]
networkingMode=mirrored
```

> [!TIP] Vantagens do Modo `mirrored`
> 1. **Paridade Absoluta:** O Windows e as distribuições WSL compartilham os mesmos endereços de rede e portas de forma bidirecional.
> 2. **Zero Bloqueios de Firewall:** Elimina problemas onde o firewall do Windows bloqueava conexões do Chrome para sub-redes virtuais Hyper-V.
> 3. **Docker Integrado:** Se o PostgreSQL com `pgvector` estiver rodando no Docker dentro do WSL (`localhost:5432`), tanto o binário quanto ferramentas no Windows se conectam no mesmo endereço sem atrito.

---

## 📊 4. Matriz Comparativa de Arquitetura

| Dimensão | Servidor MCP Local (Go) ⭐ | Native Messaging API | File System Access API |
| :--- | :--- | :--- | :--- |
| **Ambiente de Execução** | Daemon em background (Windows ou WSL) | Processo filho iniciado pelo Chrome | Direto no Chrome |
| **Suporte ao WSL2** | **Excelente** (conecta via `localhost`) | Médio (requer wrapper script no Windows) | Bom (via `\\wsl.localhost\`) |
| **Acesso a Banco de Dados** | SQLite e PostgreSQL nativos | SQLite e PostgreSQL nativos | Apenas arquivos físicos |
| **Busca Semântica & TurboQuant**| Sim (motor completo em Go) | Sim (motor completo em Go) | Não (limitado a JS) |
| **Dependência Externa** | Binário `mem` rodando | Binário `mem` registrado no OS | Nenhuma |

---

## 🔗 Referências e Rastreabilidade

- **[[docs/adr/021-servidor-mcp-com-transporte-http-sse.md|ADR-021]]**: Servidor MCP com Transporte HTTP e Server-Sent Events (SSE).
- **[[docs/adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md|ADR-059]]**: SPA React/Vite na Viewer servida pelo MCP.
- **[[docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md|ADR-069]]**: Imutabilidade de Arquivos, Resolução de Caminhos Relativos e Cérebro no GitHub.
- **[[docs/adr/070-extensao-chrome-smart-capture-e-chat-jarvis.md|ADR-070]]**: Conversão da Viewer em Extensão Chrome e Assistente Completo Jarvis.
- **[[docs/designer/VIEWER_TO_CHROME_EXTENSION_SPEC.md|Especificação Master da Extensão]]**: Guia de telas e componentes shadcn/ui.
