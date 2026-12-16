package kloksgo

import "testing"

func TestKloksGO(t *testing.T) {
	aiko := NewAikoRuntime()
	aiko.RegisterFunction("double", func(x int) int { return x * 2 })
	aiko.RegisterFunction("inc", func(x int) int { return x + 1 })
	res := aiko.ExecutePipeline([]string{"double", "inc"}, 3)
	if len(res) != 2 || res[0] != 6 || res[1] != 7 {
		t.Fatalf("ExecutePipeline=%v", res)
	}
	aiko.AddNode("start", func(s map[string]any) map[string]any { return map[string]any{"step": 2} })
	aiko.AddNode("end", func(s map[string]any) map[string]any { return map[string]any{"done": true} })
	aiko.AddEdge("start", "end")
	ctx, visited := aiko.RunGraph("start", map[string]any{"step": 1})
	if ctx["done"] != true || len(visited) != 2 {
		t.Fatal("RunGraph failed")
	}
	if aiko.ResolveIntent("Play Track") != "play" {
		t.Fatal("ResolveIntent failed")
	}
}
