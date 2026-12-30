package journeys

import (
	"fmt"
	"hash/fnv"
)

const (
	elsePath = "else"
	skipped  = "skipped"
)

type node struct {
	Step
	next string
}

func (n node) enter(path string) decision {
	for _, r := range n.routes() {
		if r.id == path && len(r.steps) > 0 {
			return decision{next: r.steps[0].ID, outcome: path}
		}
	}

	return decision{next: n.next, outcome: path}
}

func (d Definition) nodes() map[string]node {
	out := map[string]node{}
	_ = d.walk(func(n node, _ int) error {
		out[n.ID] = n
		return nil
	})
	return out
}

func (d Definition) walk(visit func(n node, level int) error) error {
	return walkSteps(d.Steps, "", 1, visit)
}

func walkSteps(steps []Step, next string, level int, visit func(n node, level int) error) error {
	for i, s := range steps {
		last := i == len(steps)-1
		if s.Exit != nil && !last {
			return fmt.Errorf("step %s: no step can follow an exit", s.ID)
		}

		after := next
		if !last {
			after = steps[i+1].ID
		}

		if err := visit(node{s, after}, level); err != nil {
			return err
		}

		for _, r := range s.routes() {
			if err := walkSteps(r.steps, after, level+1, visit); err != nil {
				return err
			}
		}
	}

	return nil
}

type route struct {
	id    string
	steps []Step
}

func (s Step) routes() []route {
	switch {
	case s.WaitUntil != nil:
		return pathRoutes(s.WaitUntil.Paths, s.WaitUntil.Else)
	case s.Branch != nil:
		return pathRoutes(s.Branch.Paths, s.Branch.Else)
	case s.Split != nil:
		return s.Split.routes()
	}

	return nil
}

func pathRoutes(paths []Path, otherwise []Step) []route {
	out := make([]route, 0, len(paths)+1)
	for _, p := range paths {
		out = append(out, route{p.ID, p.Steps})
	}

	return append(out, route{elsePath, otherwise})
}

func (s Split) routes() []route {
	out := make([]route, len(s.Paths))
	for i, p := range s.Paths {
		out[i] = route{p.ID, p.Steps}
	}

	return out
}

func (s Split) pick(key string) string {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(key))
	n := int(hash.Sum32() % 100)
	for _, p := range s.Paths {
		if n < p.Percent {
			return p.ID
		}

		n -= p.Percent
	}

	return s.Paths[len(s.Paths)-1].ID
}
