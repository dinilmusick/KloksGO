package kloksgo

import "strings"

type AikoRuntime struct {
	functions map[string]func(int) int
	nodes     map[string]func(map[string]any) map[string]any
	edges     map[string][]string
	routes    map[string]func(map[string]any) map[string]any
}

func NewAikoRuntime() *AikoRuntime {
	return &AikoRuntime{
		functions: map[string]func(int) int{},
		nodes:     map[string]func(map[string]any) map[string]any{},
		edges:     map[string][]string{},
		routes:    map[string]func(map[string]any) map[string]any{},
	}
}

func (a *AikoRuntime) RegisterFunction(name string, fn func(int) int) { a.functions[name] = fn }
func (a *AikoRuntime) ExecutePipeline(steps []string, val int) []int {
	out := make([]int, 0, len(steps))
	cur := val
	for _, s := range steps {
		cur = a.functions[s](cur)
		out = append(out, cur)
	}
	return out
}

func (a *AikoRuntime) AddNode(id string, fn func(map[string]any) map[string]any) { a.nodes[id] = fn }
func (a *AikoRuntime) AddEdge(src, dst string)                                   { a.edges[src] = append(a.edges[src], dst) }
func (a *AikoRuntime) RunGraph(start string, state map[string]any) (map[string]any, []string) {
	ctx := map[string]any{}
	for k, v := range state {
		ctx[k] = v
	}
	visited := []string{}
	cur := start
	for cur != "" {
		visited = append(visited, cur)
		if fn, ok := a.nodes[cur]; ok {
			for k, v := range fn(ctx) {
				ctx[k] = v
			}
		}
		if len(a.edges[cur]) > 0 {
			cur = a.edges[cur][0]
		} else {
			cur = ""
		}
	}
	return ctx, visited
}

func (a *AikoRuntime) ResolveIntent(u string) string {
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(u)))
	if len(parts) == 0 {
		return "none"
	}
	return parts[0]
}
