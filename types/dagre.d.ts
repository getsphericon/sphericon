// everything it exports would be any. These are the parts the canvas calls (flowLayout.ts).
declare module '@dagrejs/dagre' {
  export namespace graphlib {
    class Graph {
      setGraph(label: { rankdir: 'TB'; ranksep: number; nodesep: number }): this
      setDefaultEdgeLabel(label: () => object): this
      setNode(id: string, size: { width: number; height: number }): this
      setEdge(source: string, target: string): this
      node(id: string): { x?: number; y?: number }
    }
  }
  export function layout(
    graph: graphlib.Graph,
    options: { disableOptimalOrderHeuristic: boolean },
  ): void
}
