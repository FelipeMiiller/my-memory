import * as React from "react"
import { Link2, X } from "lucide-react"
import { useWikilinks } from "@/lib/cortex-client"

/**
 * Repositório de destino da anotação.
 *
 * A anotação é **sempre** gravada em `repo_central` (o Cérebro — ADR-069),
 * então o autocomplete tem que listar os documentos **desse** vault. Sem
 * informar o repositório, o backend usa o repositório padrão (o de código) e
 * o usuário escolheria um documento que não existe onde a anotação vai
 * parar — a aresta nasceria órfã.
 */
const TARGET_REPOSITORY = "repo_central"

/**
 * Títulos que não formam um wikilink válido.
 *
 * A aresta é materializada como `[[rel:links_to:<título>]]`, e o parser Go
 * (`internal/parser/wikilinks.go`) usa `#` como âncora e `|` como alias: um
 * título com esses caracteres **trunca o destino** e a aresta nasce quebrada.
 */
function isLinkableTitle(title: string): boolean {
  return title.length > 0 && !/[#|\]]/.test(title)
}

/**
 * Campo "vincular a um documento" do card de proposta (ADR-075 D-2).
 *
 * O vínculo é **opcional**: quando não há documento escolhido, a anotação é
 * gravada avulsa — mesmo caminho de código, mesmo resultado no banco.
 *
 * O autocomplete consulta `GET /api/cortex/notes/wikilinks`, que casa por
 * título ou caminho relativo nas notas já indexadas. O valor escolhido é o
 * **título** da nota, porque é o que o parser resolve ao materializar a
 * aresta `[[rel:links_to:<título>]]`.
 */
export function ProposalLinkField({
  value,
  onChange,
}: {
  value?: string
  onChange: (value: string | undefined) => void
}) {
  const [query, setQuery] = React.useState("")
  const [open, setOpen] = React.useState(false)
  const trimmed = query.trim()
  const { data: suggestions } = useWikilinks(
    trimmed,
    TARGET_REPOSITORY,
    open && trimmed.length >= 2
  )

  const linkable = (suggestions ?? []).filter((suggestion) =>
    isLinkableTitle(suggestion.title || suggestion.label)
  )

  function pick(target: string) {
    onChange(target)
    setQuery("")
    setOpen(false)
  }

  function clear() {
    onChange(undefined)
    setQuery("")
  }

  if (value) {
    return (
      <div>
        <label className="text-[10px] text-[#94A3B8] block mb-0.5">
          Vincular a um documento (opcional)
        </label>
        <div className="flex items-center gap-1.5">
          <span className="flex-1 min-w-0 truncate rounded bg-[#0B0D14] border border-[#A855F7]/50 px-2 py-1 text-[10px] text-[#C084FC]">
            [[{value}]]
          </span>
          <button
            type="button"
            onClick={clear}
            title="Remover vínculo"
            className="p-1 rounded text-[#94A3B8] hover:text-white hover:bg-[#1F2937] cursor-pointer"
          >
            <X className="h-3 w-3" />
          </button>
        </div>
      </div>
    )
  }

  return (
    <div className="relative">
      <label className="text-[10px] text-[#94A3B8] block mb-0.5">
        Vincular a um documento (opcional)
      </label>
      <div className="flex items-center gap-1.5">
        <Link2 className="h-3 w-3 shrink-0 text-[#94A3B8]" />
        <input
          type="text"
          value={query}
          onChange={(e) => {
            setQuery(e.target.value)
            setOpen(true)
          }}
          onFocus={() => setOpen(true)}
          onBlur={() => window.setTimeout(() => setOpen(false), 150)}
          placeholder="Buscar por título…"
          className="w-full bg-[#0B0D14] border border-[#374151] rounded px-2 py-1 text-[10px] text-white focus:border-[#A855F7] outline-none"
        />
      </div>

      {open && linkable.length > 0 && (
        <ul className="absolute z-40 mt-1 w-full max-h-40 overflow-auto rounded border border-[#374151] bg-[#1F2937] shadow-xl">
          {linkable.slice(0, 8).map((suggestion) => (
            <li key={suggestion.path}>
              <button
                type="button"
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => pick(suggestion.title || suggestion.label)}
                className="w-full text-left px-2 py-1 text-[10px] text-slate-200 hover:bg-[#A855F7]/20 cursor-pointer"
              >
                <span className="text-white">{suggestion.title || suggestion.label}</span>
                <span className="ml-1 text-[#94A3B8]">{suggestion.path}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
