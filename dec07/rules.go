package main

import (
	"fmt"
	"sort"
	"strings"
)

type canonicalNameFinder interface {
	canonical(s string) string
}

type subjectValueFinder interface {
	valueFor(subject string) point
}

type rule interface {
	eval(rf subjectValueFinder) point
	dependencies() []string
	withRenamedDeps(finder canonicalNameFinder) rule
	relatedRules(subject string) []ruleWithSubject
	String() string
}

type absRule struct {
	x, y int
}

func (r absRule) eval(_ subjectValueFinder) point            { return point{r.x, r.y} }
func (r absRule) dependencies() []string                     { return nil }
func (r absRule) withRenamedDeps(_ canonicalNameFinder) rule { return r }
func (r absRule) relatedRules(_ string) []ruleWithSubject    { return nil }
func (r absRule) String() string                             { return fmt.Sprintf("abs %d %d", r.x, r.y) }

type betweenRule struct {
	first, second string
}

func (r betweenRule) eval(rf subjectValueFinder) point {
	p1 := rf.valueFor(r.first)
	p2 := rf.valueFor(r.second)
	return point{(p1.x + p2.x) / 2, (p1.y + p2.y) / 2}
}

func (r betweenRule) dependencies() []string { return []string{r.first, r.second} }

func (r betweenRule) withRenamedDeps(finder canonicalNameFinder) rule {
	r.first = finder.canonical(r.first)
	r.second = finder.canonical(r.second)
	return r
}

func (r betweenRule) relatedRules(subject string) []ruleWithSubject {
	return []ruleWithSubject{
		{
			subject: r.first,
			rule: sideRule{
				mid:   subject,
				other: r.second,
			},
		},
		{
			subject: r.second,
			rule: sideRule{
				mid:   subject,
				other: r.first,
			},
		},
	}
}

func (r betweenRule) String() string {
	deps := []string{r.first, r.second}
	sort.Strings(deps)
	ds := strings.Join(deps, " and ")
	return fmt.Sprintf("bet %s", ds)
}

type relRule struct {
	relativeTo       string
	xOffset, yOffset int
}

func (r relRule) eval(rf subjectValueFinder) point {
	p := rf.valueFor(r.relativeTo)
	return point{p.x + r.xOffset, p.y + r.yOffset}
}

func (r relRule) dependencies() []string { return []string{r.relativeTo} }

func (r relRule) withRenamedDeps(finder canonicalNameFinder) rule {
	r.relativeTo = finder.canonical(r.relativeTo)
	return r
}

func (r relRule) relatedRules(subject string) []ruleWithSubject {
	return []ruleWithSubject{
		{
			subject: r.relativeTo,
			rule: relRule{
				relativeTo: subject,
				xOffset:    -r.xOffset,
				yOffset:    -r.yOffset,
			},
		},
	}
}

func (r relRule) String() string {
	return fmt.Sprintf("rel %s %d %d", r.relativeTo, r.xOffset, r.yOffset)
}

type sideRule struct {
	other, mid string
}

func (r sideRule) eval(rf subjectValueFinder) point {
	p1 := rf.valueFor(r.other)
	p := rf.valueFor(r.mid)
	return point{2*p.x - p1.x, 2*p.y - p1.y}
}

func (r sideRule) dependencies() []string {
	return []string{r.other, r.mid}
}

func (r sideRule) withRenamedDeps(finder canonicalNameFinder) rule {
	r.other = finder.canonical(r.other)
	r.mid = finder.canonical(r.mid)
	return r
}

func (r sideRule) relatedRules(subject string) []ruleWithSubject {
	return nil // this rule is synthetic and derived from main rule
}

func (r sideRule) String() string {
	return fmt.Sprintf("opposite %s mid: %s", r.other, r.mid)
}
