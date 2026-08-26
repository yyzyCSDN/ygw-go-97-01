package seq

import (
	"fmt"
	"strings"

	"coalconveyor/internal/belt"
)

type Plan struct {
	Line  []string
	Order []string
}

func (p *Plan) LineJoined() string {
	return strings.Join(p.Line, ",")
}

type Planner struct {
	belts *belt.Service
}

func NewPlanner(belts *belt.Service) *Planner {
	return &Planner{belts: belts}
}

func (p *Planner) Build(line []string) (*Plan, error) {
	if len(line) == 0 {
		return nil, fmt.Errorf("line must contain at least one belt")
	}
	seen := make(map[string]bool, len(line))
	for _, id := range line {
		if seen[id] {
			return nil, fmt.Errorf("duplicate belt %s in line", id)
		}
		seen[id] = true
		if _, err := p.belts.Status(id); err != nil {
			return nil, err
		}
	}
	return &Plan{
		Line:  append([]string(nil), line...),
		Order: ReverseOrder(line),
	}, nil
}
