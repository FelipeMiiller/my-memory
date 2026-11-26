import { useEffect, useRef, useState, useCallback, useMemo } from "react"
import type { GraphViewNode, GraphViewEdge } from "@/lib/schemas"
import { Button } from "@/components/ui/button"

export interface GraphCanvasProps {
  nodes: GraphViewNode[]
  edges: GraphViewEdge[]
  onSelectNode?: (node: GraphViewNode) => void
  onOpenNote?: (nodeId: string) => void
  selectedNodeId?: string | null
  height?: number | string
}

interface SimNode extends GraphViewNode {
  x: number
  y: number
  vx: number
  vy: number
  computedRadius: number
  pinned?: boolean
}

interface SimEdge {
  source: SimNode
  target: SimNode
  relation: string
  epistemic_status?: string
  weight: number
  color?: string
}

export function GraphCanvas({
  nodes,
  edges,
  onSelectNode,
  onOpenNote,
  selectedNodeId,
  height = 560,
}: GraphCanvasProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)

  // Camera state
  const [zoom, setZoom] = useState(1.0)
  const [pan, setPan] = useState({ x: 0, y: 0 })
  const [search, setSearch] = useState("")
  const [hoveredNode, setHoveredNode] = useState<SimNode | null>(null)
  const [tooltipPos, setTooltipPos] = useState<{ x: number; y: number } | null>(null)

  // Simulation state refs
  const simNodesRef = useRef<SimNode[]>([])
  const simEdgesRef = useRef<SimEdge[]>([])
  const animFrameRef = useRef<number | null>(null)
  const isDraggingCanvasRef = useRef(false)
  const draggedNodeRef = useRef<SimNode | null>(null)
  const dragStartPosRef = useRef({ x: 0, y: 0 })
  const alphaRef = useRef(1.0)

  // Initialize simulation nodes and edges
  useEffect(() => {
    if (!nodes || nodes.length === 0) {
      simNodesRef.current = []
      simEdgesRef.current = []
      return
    }

    const width = containerRef.current?.clientWidth || 800
    const heightNum = typeof height === "number" ? height : 560
    const centerX = width / 2
    const centerY = heightNum / 2

    // Preserve existing positions if possible, or initialize around center
    const existingMap = new Map(simNodesRef.current.map((n) => [n.id, n]))
    const newSimNodes: SimNode[] = nodes.map((node, i) => {
      const existing = existingMap.get(node.id)
      const pr = node.pagerank ?? 0.05
      const deg = (node.in_degree ?? 0) + (node.out_degree ?? 0)
      const baseRadius = node.radius ?? (10 + Math.min(30, deg * 2 + pr * 100))

      if (existing) {
        return {
          ...existing,
          ...node,
          computedRadius: Math.max(8, baseRadius),
        }
      }

      // Arrange in a spiral around center
      const angle = i * 0.5
      const dist = 30 + Math.sqrt(i) * 35
      return {
        ...node,
        x: centerX + Math.cos(angle) * dist + (Math.random() - 0.5) * 20,
        y: centerY + Math.sin(angle) * dist + (Math.random() - 0.5) * 20,
        vx: 0,
        vy: 0,
        computedRadius: Math.max(8, baseRadius),
      }
    })

    const nodeMap = new Map(newSimNodes.map((n) => [n.id, n]))
    const newSimEdges: SimEdge[] = []

    for (const edge of edges) {
      const s = nodeMap.get(edge.source)
      const t = nodeMap.get(edge.target)
      if (s && t) {
        newSimEdges.push({
          source: s,
          target: t,
          relation: edge.relation || "links_to",
          epistemic_status: edge.epistemic_status,
          weight: edge.weight ?? 1.0,
          color: edge.color,
        })
      }
    }

    simNodesRef.current = newSimNodes
    simEdgesRef.current = newSimEdges
    alphaRef.current = 1.0
  }, [nodes, edges, height])

  // Center / reset camera view
  const resetCamera = useCallback(() => {
    setZoom(1.0)
    setPan({ x: 0, y: 0 })
    alphaRef.current = 0.5
  }, [])

  // Zoom controls
  const handleZoom = (factor: number) => {
    setZoom((prev) => Math.min(3.5, Math.max(0.2, prev * factor)))
  }

  // Animation and physics simulation loop
  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    const ctx = canvas.getContext("2d")
    if (!ctx) return

    let isMounted = true

    const runFrame = () => {
      if (!isMounted) return

      const width = canvas.width / (window.devicePixelRatio || 1)
      const heightVal = canvas.height / (window.devicePixelRatio || 1)
      const centerX = width / 2
      const centerY = heightVal / 2

      const simNodes = simNodesRef.current
      const simEdges = simEdgesRef.current

      // Step physics if simulation is active (alpha > 0.005)
      if (alphaRef.current > 0.005 && simNodes.length > 0) {
        const alpha = alphaRef.current
        const kRepulsion = 800 * alpha
        const kSpring = 0.04 * alpha
        const kGravity = 0.015 * alpha
        const damping = 0.85

        // 1. Repulsion between nodes (com amostragem adaptativa para preservar 60 FPS em grafos densos)
        const nodeLimit = Math.min(simNodes.length, 250)
        const step = simNodes.length > 250 ? Math.ceil(simNodes.length / 50) : 1
        for (let i = 0; i < nodeLimit; i++) {
          const n1 = simNodes[i]
          for (let j = i + 1; j < simNodes.length; j += step) {
            const n2 = simNodes[j]
            const dx = n2.x - n1.x
            const dy = n2.y - n1.y
            const distSq = dx * dx + dy * dy + 100
            const dist = Math.sqrt(distSq)
            const minSpace = n1.computedRadius + n2.computedRadius + 15

            let force = (kRepulsion * 60) / distSq
            if (dist < minSpace) {
              force += (minSpace - dist) * 0.15 * alpha
            }

            const fx = (dx / dist) * force
            const fy = (dy / dist) * force

            if (!n1.pinned) {
              n1.vx -= fx
              n1.vy -= fy
            }
            if (!n2.pinned) {
              n2.vx += fx
              n2.vy += fy
            }
          }
        }

        // 2. Attraction along edges (simula física nas top arestas para suavidade constante)
        const edgeLimit = Math.min(simEdges.length, 400)
        for (let ei = 0; ei < edgeLimit; ei++) {
          const edge = simEdges[ei]
          const s = edge.source
          const t = edge.target
          const dx = t.x - s.x
          const dy = t.y - s.y
          const dist = Math.sqrt(dx * dx + dy * dy) || 1
          const idealDist = 70 + (s.computedRadius + t.computedRadius)

          const force = (dist - idealDist) * kSpring * edge.weight
          const fx = (dx / dist) * force
          const fy = (dy / dist) * force

          if (!s.pinned) {
            s.vx += fx
            s.vy += fy
          }
          if (!t.pinned) {
            t.vx -= fx
            t.vy -= fy
          }
        }

        // 3. Center gravity and velocity update
        for (const n of simNodes) {
          if (!n.pinned) {
            n.vx += (centerX - n.x) * kGravity
            n.vy += (centerY - n.y) * kGravity

            n.vx *= damping
            n.vy *= damping

            n.x += n.vx
            n.y += n.vy
          }
        }

        // Decay simulation energy
        alphaRef.current *= simNodes.length > 200 ? 0.96 : 0.985
      }

      // Render frame
      const dpr = window.devicePixelRatio || 1
      ctx.save()
      ctx.scale(dpr, dpr)
      ctx.clearRect(0, 0, width, heightVal)

      // Apply camera pan & zoom
      ctx.save()
      ctx.translate(centerX + pan.x, centerY + pan.y)
      ctx.scale(zoom, zoom)
      ctx.translate(-centerX, -centerY)

      // Filter highlights
      const query = search.trim().toLowerCase()

      // Draw Edges
      for (const edge of simEdges) {
        const s = edge.source
        const t = edge.target

        const isHighlighted =
          hoveredNode && (s.id === hoveredNode.id || t.id === hoveredNode.id)
        const isDimmed =
          query &&
          !s.title.toLowerCase().includes(query) &&
          !t.title.toLowerCase().includes(query)

        ctx.beginPath()
        ctx.moveTo(s.x, s.y)
        ctx.lineTo(t.x, t.y)

        if (edge.epistemic_status === "INFERRED") {
          ctx.setLineDash([4, 4])
        } else {
          ctx.setLineDash([])
        }

        if (isHighlighted) {
          ctx.strokeStyle = "#38bdf8"
          ctx.lineWidth = 2.5
        } else if (isDimmed) {
          ctx.strokeStyle = "rgba(71, 85, 105, 0.2)"
          ctx.lineWidth = 1
        } else {
          ctx.strokeStyle = edge.color || "rgba(100, 116, 139, 0.4)"
          ctx.lineWidth = Math.min(3, 1 + edge.weight * 0.8)
        }
        ctx.stroke()
        ctx.setLineDash([])

        // Draw small arrow head
        const angle = Math.atan2(t.y - s.y, t.x - s.x)
        const arrowDist = t.computedRadius + 4
        const ax = t.x - Math.cos(angle) * arrowDist
        const ay = t.y - Math.sin(angle) * arrowDist

        ctx.beginPath()
        ctx.fillStyle = ctx.strokeStyle
        ctx.moveTo(ax, ay)
        ctx.lineTo(
          ax - Math.cos(angle - Math.PI / 7) * 7,
          ay - Math.sin(angle - Math.PI / 7) * 7
        )
        ctx.lineTo(
          ax - Math.cos(angle + Math.PI / 7) * 7,
          ay - Math.sin(angle + Math.PI / 7) * 7
        )
        ctx.closePath()
        ctx.fill()
      }

      // Draw Nodes
      for (const node of simNodes) {
        const isSelected = selectedNodeId === node.id
        const isHovered = hoveredNode?.id === node.id
        const matchesQuery =
          !query ||
          node.title.toLowerCase().includes(query) ||
          node.id.toLowerCase().includes(query)
        const isDimmed = query && !matchesQuery

        const radius = node.computedRadius * (isHovered ? 1.15 : 1.0)

        // Outer aura / glow for selected or hovered
        if (isSelected || isHovered) {
          ctx.beginPath()
          ctx.arc(node.x, node.y, radius + 6, 0, Math.PI * 2)
          ctx.fillStyle = isSelected
            ? "rgba(56, 189, 248, 0.4)"
            : "rgba(255, 255, 255, 0.2)"
          ctx.fill()
        }

        // Node Circle
        ctx.beginPath()
        ctx.arc(node.x, node.y, radius, 0, Math.PI * 2)
        ctx.fillStyle = isDimmed
          ? "rgba(71, 85, 105, 0.3)"
          : node.color || node.community_color || "#3b82f6"
        ctx.fill()

        ctx.lineWidth = isSelected ? 3 : isHovered ? 2 : 1.5
        ctx.strokeStyle = isSelected
          ? "#ffffff"
          : isHovered
            ? "#38bdf8"
            : "rgba(255, 255, 255, 0.35)"
        ctx.stroke()

        // Node Label
        const showLabel = zoom >= 0.7 || isHovered || isSelected || matchesQuery
        if (showLabel && !isDimmed) {
          const labelText = node.title || node.id
          ctx.font = `${isHovered || isSelected ? "bold " : ""}11px -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif`
          ctx.textAlign = "center"
          ctx.textBaseline = "top"

          // Measure background capsule
          const metrics = ctx.measureText(labelText)
          const bgPadding = 4
          const textY = node.y + radius + 3

          ctx.fillStyle = "rgba(15, 23, 42, 0.85)"
          ctx.beginPath()
          ctx.roundRect(
            node.x - metrics.width / 2 - bgPadding,
            textY - 1,
            metrics.width + bgPadding * 2,
            15,
            4
          )
          ctx.fill()

          ctx.fillStyle = isSelected ? "#38bdf8" : "#f8fafc"
          ctx.fillText(labelText, node.x, textY)
        }
      }

      ctx.restore()
      ctx.restore()

      animFrameRef.current = requestAnimationFrame(runFrame)
    }

    animFrameRef.current = requestAnimationFrame(runFrame)

    return () => {
      isMounted = false
      if (animFrameRef.current) {
        cancelAnimationFrame(animFrameRef.current)
      }
    }
  }, [pan, zoom, search, selectedNodeId, hoveredNode])

  // Handle Resize of Canvas
  useEffect(() => {
    const handleResize = () => {
      const container = containerRef.current
      const canvas = canvasRef.current
      if (!container || !canvas) return

      const dpr = window.devicePixelRatio || 1
      const rect = container.getBoundingClientRect()
      canvas.width = rect.width * dpr
      canvas.height = (typeof height === "number" ? height : 560) * dpr
      canvas.style.width = `${rect.width}px`
      canvas.style.height = `${typeof height === "number" ? height : 560}px`
      alphaRef.current = 0.5
    }

    handleResize()
    window.addEventListener("resize", handleResize)
    return () => window.removeEventListener("resize", handleResize)
  }, [height])

  // Transform screen coordinate to graph space
  const screenToGraph = useCallback(
    (clientX: number, clientY: number) => {
      const canvas = canvasRef.current
      if (!canvas) return { x: 0, y: 0 }
      const rect = canvas.getBoundingClientRect()
      const dpr = window.devicePixelRatio || 1
      const width = canvas.width / dpr
      const heightVal = canvas.height / dpr
      const centerX = width / 2
      const centerY = heightVal / 2

      const mouseX = clientX - rect.left
      const mouseY = clientY - rect.top

      const graphX = (mouseX - (centerX + pan.x)) / zoom + centerX
      const graphY = (mouseY - (centerY + pan.y)) / zoom + centerY

      return { x: graphX, y: graphY }
    },
    [pan, zoom]
  )

  // Find node under mouse
  const getNodeAt = useCallback(
    (graphX: number, graphY: number): SimNode | null => {
      const simNodes = simNodesRef.current
      for (let i = simNodes.length - 1; i >= 0; i--) {
        const n = simNodes[i]
        const dx = n.x - graphX
        const dy = n.y - graphY
        if (dx * dx + dy * dy <= (n.computedRadius + 6) * (n.computedRadius + 6)) {
          return n
        }
      }
      return null
    },
    []
  )

  // Mouse event handlers
  const handleMouseDown = (e: React.MouseEvent<HTMLCanvasElement>) => {
    const { x, y } = screenToGraph(e.clientX, e.clientY)
    const node = getNodeAt(x, y)

    if (node) {
      draggedNodeRef.current = node
      node.pinned = true
      alphaRef.current = 0.4
    } else {
      isDraggingCanvasRef.current = true
      dragStartPosRef.current = { x: e.clientX - pan.x, y: e.clientY - pan.y }
    }
  }

  const handleMouseMove = (e: React.MouseEvent<HTMLCanvasElement>) => {
    const canvas = canvasRef.current
    if (!canvas) return

    if (draggedNodeRef.current) {
      const { x, y } = screenToGraph(e.clientX, e.clientY)
      draggedNodeRef.current.x = x
      draggedNodeRef.current.y = y
      draggedNodeRef.current.vx = 0
      draggedNodeRef.current.vy = 0
      alphaRef.current = 0.3
      return
    }

    if (isDraggingCanvasRef.current) {
      setPan({
        x: e.clientX - dragStartPosRef.current.x,
        y: e.clientY - dragStartPosRef.current.y,
      })
      return
    }

    // Hover detection
    const { x, y } = screenToGraph(e.clientX, e.clientY)
    const node = getNodeAt(x, y)

    if (node) {
      setHoveredNode(node)
      const rect = canvas.getBoundingClientRect()
      setTooltipPos({ x: e.clientX - rect.left, y: e.clientY - rect.top })
      canvas.style.cursor = "pointer"
    } else {
      setHoveredNode(null)
      setTooltipPos(null)
      canvas.style.cursor = "grab"
    }
  }

  const handleMouseUp = () => {
    if (draggedNodeRef.current) {
      draggedNodeRef.current.pinned = false
      draggedNodeRef.current = null
      alphaRef.current = 0.3
    }
    isDraggingCanvasRef.current = false
  }

  const handleClick = (e: React.MouseEvent<HTMLCanvasElement>) => {
    const { x, y } = screenToGraph(e.clientX, e.clientY)
    const node = getNodeAt(x, y)
    if (node && onSelectNode) {
      onSelectNode(node)
    }
  }

  const handleWheel = (e: React.WheelEvent<HTMLCanvasElement>) => {
    e.preventDefault()
    const zoomFactor = e.deltaY < 0 ? 1.12 : 0.89
    setZoom((prev) => Math.min(3.5, Math.max(0.2, prev * zoomFactor)))
  }

  // Active node stats
  const activeNode = useMemo(() => {
    if (!selectedNodeId) return null
    return nodes.find((n) => n.id === selectedNodeId) || null
  }, [nodes, selectedNodeId])

  return (
    <div
      ref={containerRef}
      className="relative w-full rounded-xl border border-border bg-[#090d16] overflow-hidden select-none"
      style={{ height }}
    >
      {/* Top Toolbar (busca rápida) */}
      <div className="absolute top-3 left-3 z-10 flex items-center gap-2 bg-background/85 backdrop-blur-md border border-border rounded-lg p-1.5 shadow-lg">
        <input
          type="text"
          placeholder="Filtrar nós…"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="h-7 w-32 sm:w-44 rounded-md bg-secondary/60 px-2.5 text-xs text-foreground placeholder:text-muted-foreground border border-border focus:outline-none focus:ring-1 focus:ring-primary"
        />
      </div>

      {/* Footer Zoom & Reset Controls */}
      <div className="absolute bottom-3 right-3 z-20 flex items-center gap-1 bg-background/85 backdrop-blur-md border border-border rounded-lg p-1 shadow-md">
        <Button
          type="button"
          size="sm"
          variant="outline"
          className="h-7 px-2 text-xs"
          onClick={() => handleZoom(1.2)}
          title="Zoom in"
        >
          +
        </Button>
        <Button
          type="button"
          size="sm"
          variant="outline"
          className="h-7 px-2 text-xs"
          onClick={() => handleZoom(0.8)}
          title="Zoom out"
        >
          –
        </Button>
        <Button
          type="button"
          size="sm"
          variant="outline"
          className="h-7 px-2 text-xs"
          onClick={resetCamera}
          title="Redefinir câmera"
        >
          Redefinir
        </Button>
      </div>

      {/* Top Right Counter */}
      <div className="absolute top-3 right-3 z-10 flex items-center gap-2 bg-background/80 backdrop-blur-md border border-border rounded-lg px-2.5 py-1 text-xs text-muted-foreground shadow-sm">
        <span>
          <strong className="text-foreground">{nodes.length}</strong> nós
        </span>
        <span>•</span>
        <span>
          <strong className="text-foreground">{edges.length}</strong> arestas
        </span>
        <span>•</span>
        <span>{Math.round(zoom * 100)}%</span>
      </div>

      {/* Interactive HTML5 Canvas */}
      <canvas
        ref={canvasRef}
        onMouseDown={handleMouseDown}
        onMouseMove={handleMouseMove}
        onMouseUp={handleMouseUp}
        onMouseLeave={handleMouseUp}
        onClick={handleClick}
        onWheel={handleWheel}
        className="w-full h-full cursor-grab active:cursor-grabbing block"
      />

      {/* Hover Tooltip */}
      {hoveredNode && tooltipPos && (
        <div
          className="pointer-events-none absolute z-20 rounded-lg border border-border bg-popover/95 p-2.5 text-xs text-popover-foreground shadow-xl backdrop-blur-md max-w-xs"
          style={{
            left: tooltipPos.x + 12,
            top: Math.max(tooltipPos.y - 10, 10),
          }}
        >
          <div className="flex items-center gap-2 font-semibold">
            <span
              className="inline-block h-2.5 w-2.5 rounded-full"
              style={{
                backgroundColor:
                  hoveredNode.color ||
                  hoveredNode.community_color ||
                  "#3b82f6",
              }}
            />
            <span className="truncate">{hoveredNode.title || hoveredNode.id}</span>
          </div>
          <div className="mt-1 text-[11px] text-muted-foreground space-y-0.5">
            <div>Tipo: <span className="text-foreground font-medium">{hoveredNode.type}</span></div>
            {hoveredNode.community_label && (
              <div>Comunidade: <span className="text-foreground">{hoveredNode.community_label}</span></div>
            )}
            <div className="flex gap-2">
              <span>In: {hoveredNode.in_degree ?? 0}</span>
              <span>Out: {hoveredNode.out_degree ?? 0}</span>
              {hoveredNode.pagerank !== undefined && (
                <span>PR: {hoveredNode.pagerank.toFixed(4)}</span>
              )}
            </div>
          </div>
        </div>
      )}

      {/* Selected Node Drawer / Pill at Bottom */}
      {activeNode && (
        <div className="absolute bottom-3 left-3 right-3 z-10 flex flex-wrap items-center justify-between gap-2 bg-card/90 backdrop-blur-md border border-border rounded-lg px-4 py-2 text-xs shadow-lg">
          <div className="flex items-center gap-2.5 min-w-0">
            <span
              className="h-3 w-3 rounded-full shrink-0"
              style={{ backgroundColor: activeNode.color || "#3b82f6" }}
            />
            <div className="min-w-0">
              <p className="font-semibold text-foreground truncate">
                {activeNode.title || activeNode.id}
              </p>
              <p className="text-[11px] text-muted-foreground truncate">
                {activeNode.id} • {activeNode.type}
              </p>
            </div>
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <Button
              type="button"
              size="sm"
              variant="outline"
              className="h-7 text-xs"
              onClick={() => {
                if (onOpenNote) {
                  onOpenNote(activeNode.id)
                } else {
                  window.location.assign(`/notes?path=${encodeURIComponent(activeNode.id)}`)
                }
              }}
            >
              Abrir nota ↗
            </Button>
          </div>
        </div>
      )}
    </div>
  )
}
