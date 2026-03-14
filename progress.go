package main

import (
	"fmt"
	"os"
)

type Progress struct {
	step    string
	stepIdx int
	steps   [3][2]int
}

func NewProgress() *Progress {
	return &Progress{
		steps: [3][2]int{{0, 10}, {10, 90}, {90, 100}},
	}
}

func (p *Progress) Step(name string) {
	p.step = name
	fmt.Fprintf(os.Stderr, "\r%-40s", name+"...")
}

func (p *Progress) Sub(current, total int) {
	if total <= 0 {
		return
	}
	r := p.steps[p.stepIdx]
	pct := r[0] + (r[1]-r[0])*current/total
	fmt.Fprintf(os.Stderr, "\r%-40s", fmt.Sprintf("%s... %d%%", p.step, pct))
}

func (p *Progress) NextStep() {
	if p.stepIdx < 2 {
		p.stepIdx++
	}
}

func (p *Progress) Done() {
	fmt.Fprintf(os.Stderr, "\r%-40s\n", "Done")
}
