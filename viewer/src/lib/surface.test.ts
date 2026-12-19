import { describe, expect, it } from "vitest"
import { resolveSurface } from "./surface"

describe("resolveSurface (contrato de superfície da viewer — ADR-074 §1)", () => {
  it('mapeia "plugin" para a superfície do plugin', () => {
    expect(resolveSurface("plugin")).toBe("plugin")
  })

  it("mapeia a ausência da flag para a PWA (superfície completa)", () => {
    expect(resolveSurface(undefined)).toBe("pwa")
  })

  it("rejeita valores desconhecidos e cai na PWA", () => {
    // A PWA é a superfície completa: um build com flag errada não pode
    // perder rotas.
    expect(resolveSurface("pwa")).toBe("pwa")
    expect(resolveSurface("")).toBe("pwa")
    expect(resolveSurface("PLUGIN")).toBe("pwa")
    expect(resolveSurface("qualquer-coisa")).toBe("pwa")
  })
})
