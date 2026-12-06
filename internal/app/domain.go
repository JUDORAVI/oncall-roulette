package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "oncall-roulette"
const ProjectName = "On-call Roulette"
const ProjectTagline = "Fair on-call rotations without the spreadsheet arguments"
const ProjectDescription = "Track shift load per engineer and rotate assignments so the pager burden stays balanced."
const ResourceName = "Engineer"

var Actions = []Action{
	{Key: "assign", Label: "Assign"},
	{Key: "rotate", Label: "Rotate"},
	{Key: "clear", Label: "Clear"},
}

func Seed() []Item {
	return []Item{
		{Name: "avery", Owner: "platform", Fields: map[string]any{"engineer": "avery", "shifts": 4, "load": 3}},
		{Name: "blake", Owner: "platform", Fields: map[string]any{"engineer": "blake", "shifts": 6, "load": 6}},
		{Name: "chen", Owner: "platform", Fields: map[string]any{"engineer": "chen", "shifts": 2, "load": 1}},
	}
}

func Defaults(it *Item) {
	if Str(it, "engineer") == "" {
		SetStr(it, "engineer", it.Name)
	}
}

func Evaluate(it *Item) error {
	load := Clamp(Num(it, "load"), 0, 100)
	fairness := Clamp(100-load*8, 0, 100)
	SetNum(it, "fairness", Round(fairness, 1))
	it.Score = Round(fairness, 1)
	if load > 6 {
		it.Status = "OVERLOADED"
	} else {
		it.Status = "BALANCED"
	}
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "assign":
		SetNum(it, "shifts", Num(it, "shifts")+1)
		SetNum(it, "load", Num(it, "load")+1)
		return "shift assigned", nil
	case "rotate":
		SetNum(it, "shifts", Num(it, "shifts")+1)
		SetNum(it, "load", Clamp(Num(it, "load")-2, 0, 100))
		return "rotation completed", nil
	case "clear":
		SetNum(it, "shifts", 0)
		SetNum(it, "load", 0)
		return "load cleared", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	SetNum(it, "load", Clamp(Num(it, "load")+(rand.Float64()-0.5)*2, 0, 100))
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	load := 0.0
	for _, it := range items {
		counts[it.Status]++
		load += Num(&it, "load")
	}
	for k, v := range counts {
		out[k] = v
	}
	if len(items) > 0 {
		out["avgLoad"] = Round(load/float64(len(items)), 1)
	}
	return out
}
