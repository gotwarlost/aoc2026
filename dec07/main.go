package main

import (
	_ "embed"
	"fmt"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type point struct {
	x, y int
}

type ruleWithSubject struct {
	subject string
	rule    rule
}

func toInt(s string) int {
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

var (
	abs      = regexp.MustCompile(`^([A-Z]+) is at (\d+),(\d+)$`)
	between  = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)
	relative = regexp.MustCompile(`^([A-Z]+) is ([+-]\d+),([+-]\d+) from ([A-Z]+)`)
)

type aliasManager struct {
	aliases map[string]string
	count   int
}

func (am *aliasManager) add(aliases []string) {
	all := append([]string{}, aliases...)
	currentCanonicals := map[string]bool{}
	for _, a := range all {
		if v, ok := am.aliases[a]; ok {
			currentCanonicals[v] = true
		}
	}
	var peers []string
	for k, v := range am.aliases {
		if currentCanonicals[v] {
			peers = append(peers, k)
		}
	}
	for k := range currentCanonicals {
		peers = append(peers, k)
	}
	all = dedupAndSort(append(all, peers...))
	am.count++
	varName := fmt.Sprintf("S%04d", am.count)
	for _, a := range all {
		am.aliases[a] = varName
	}
}

func (am *aliasManager) canonical(name string) string {
	canon, ok := am.aliases[name]
	if !ok {
		return name
	}
	return canon
}

type ruleManager struct {
	rules ruleset
	am    *aliasManager
	known map[string]point
}

type ruleset map[string][]rule

func newRuleManager(input string) *ruleManager {
	am := &aliasManager{
		aliases: map[string]string{},
	}

	rm := &ruleManager{
		am:    am,
		known: map[string]point{},
	}

	all := rm.loadRules(input)
	var compressed bool
	for {
		all, compressed = rm.compress(all, am)
		if !compressed {
			break
		}
	}

	rm.rules = rm.toRuleset(all)

	reverseAliases := map[string][]string{}
	for k := range am.aliases {
		canon := am.canonical(k)
		if canon != k {
			reverseAliases[canon] = append(reverseAliases[canon], k)
		}
	}
	log.Println("loaded rs: subjects=", len(rm.rules), "canonicals=", len(reverseAliases))

	rm.findValuesEagerly()

	/*
		log.Println("Aliases:")
		var keys []string
		for k := range reverseAliases {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			log.Printf("\t%s -> %v", k, reverseAliases[k])
		}

		log.Println("Rules:")
		keys = []string{}
		for k := range rm.rules {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, subject := range keys {
			for _, r := range rm.rules[subject] {
				log.Printf("\t%10s %s", subject, r.String())
			}
		}
		log.Println("Known values:")
		keys = []string{}
		for k := range rm.known {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, subject := range keys {
			log.Printf("\t%10s = %v", subject, rm.known[subject])
		}
	*/
	log.Println("Unique aliases:", len(reverseAliases))

	log.Println("unknown values")
	for subject, rules := range rm.rules {
		if _, ok := rm.known[subject]; ok {
			continue
		}
		for _, r := range rules {
			log.Printf("\t%10s -> %s", subject, r.String())
		}
	}
	return rm
}

func (rm *ruleManager) loadRules(text string) []ruleWithSubject {
	var all []ruleWithSubject
	relativeRules := map[string][]relRule{}

	lines := strings.Split(strings.TrimSpace(text), "\n")
	for _, line := range lines {
		var rs ruleWithSubject
		m := abs.FindStringSubmatch(line)
		if len(m) > 0 {
			r := absRule{
				x: toInt(m[2]),
				y: toInt(m[3]),
			}
			rs = ruleWithSubject{m[1], r}
		}
		m = between.FindStringSubmatch(line)
		if len(m) > 0 {
			subject := m[1]
			r := betweenRule{
				first:  m[2],
				second: m[3],
			}
			rs = ruleWithSubject{subject, r}
		}
		m = relative.FindStringSubmatch(line)
		if len(m) > 0 {
			subject := m[1]
			r := relRule{
				xOffset:    toInt(m[2]),
				yOffset:    toInt(m[3]),
				relativeTo: m[4],
			}
			rs = ruleWithSubject{subject, r}
			relativeRules[subject] = append(relativeRules[subject], r)
		}
		if rs.rule == nil {
			panic("no match for: " + line)
		}
		all = append(all, rs)
	}

	addOneLevel := func(subject string) []relRule {
		var ret []relRule
		for _, ru := range relativeRules[subject] {
			children := relativeRules[ru.relativeTo]
			for _, child := range children {
				ret = append(ret, relRule{
					relativeTo: child.relativeTo,
					xOffset:    ru.xOffset + child.xOffset,
					yOffset:    ru.yOffset + child.yOffset,
				})
			}
		}
		return ret
	}

	for subject := range relativeRules {
		for {
			rr := append([]relRule{}, relativeRules[subject]...)
			orig := len(rr)
			rr = append(rr, addOneLevel(subject)...)
			rr = dedupRelativeRules(rr)
			if len(rr) == orig {
				break
			}
			relativeRules[subject] = rr
		}
		for _, ru := range relativeRules[subject] {
			all = append(all, ruleWithSubject{subject, ru})
		}
	}

	var additional []ruleWithSubject
	for _, rs := range all {
		additional = append(additional, rs.rule.relatedRules(rs.subject)...)
	}
	all = append(all, additional...)
	return dedupRulesWithSubject(all)
}

func (rm *ruleManager) compress(all []ruleWithSubject, am *aliasManager) ([]ruleWithSubject, bool) {
	/*
		rels := map[string]map[string]bool{}
		for _, rs := range all {
			if r, ok := rs.rule.(relRule); ok {
				rels[rs.subject] = r.relativeTo
			}
		}
		for _, rs := range all {
			if r, ok := rs.rule.(betweenRule); ok {
				if
			}
		}
		for subject, rules := range betweenRules {
			for _, br := range rules {
				points := map[string]string{
					br.first:  "end",
					br.second: "end",
					subject:   "mid",
				}
				for k, originType := range points {
					for _, rr := range relativeRules[k] {
						destType := points[rr.relativeTo]
						if destType == "" {
							destType = "unknown"
						}
						log.Println("FOUND", br.String(), originType, destType, rr.String())
					}

				}
			}
		}
	*/
	hr := map[string][]string{}
	for _, rs := range all {
		hash := rs.rule.String()
		hr[hash] = append(hr[hash], rs.subject)
	}
	changes := 0
	for _, set := range hr {
		set = dedupAndSort(set)
		if len(set) == 1 {
			continue
		}
		changes++
		am.add(set)
	}

	var ret []ruleWithSubject
	for _, rs := range all {
		ret = append(ret, ruleWithSubject{
			subject: am.canonical(rs.subject),
			rule:    rs.rule.withRenamedDeps(am),
		})
	}
	ret = dedupRulesWithSubject(ret)
	return ret, changes != 0
}

func (rm *ruleManager) toRuleset(all []ruleWithSubject) ruleset {
	ret := ruleset{}
	for _, rs := range all {
		ret[rs.subject] = append(ret[rs.subject], rs.rule)
	}

	for subject, rules := range ret {
		ret[subject] = dedupRules(rules)
	}
	return ret
}

func dedupAndSort(names []string) []string {
	seen := map[string]bool{}
	var ret []string
	for _, a := range names {
		if seen[a] {
			continue
		}
		seen[a] = true
		ret = append(ret, a)
	}
	sort.Strings(ret)
	return ret
}

func dedupRulesWithSubject(rules []ruleWithSubject) []ruleWithSubject {
	seen := map[string]bool{}
	var ret []ruleWithSubject
	for _, r := range rules {
		h := fmt.Sprintf("%s:%s", r.subject, r.rule.String())
		if seen[h] {
			continue
		}
		seen[h] = true
		ret = append(ret, r)
	}
	return ret
}

func dedupRules(rules []rule) []rule {
	seen := map[string]bool{}
	var ret []rule
	for _, r := range rules {
		h := r.String()
		if seen[h] {
			continue
		}
		seen[h] = true
		ret = append(ret, r)
	}
	return ret
}

func dedupRelativeRules(rules []relRule) []relRule {
	seen := map[string]bool{}
	var ret []relRule
	for _, r := range rules {
		h := r.String()
		if seen[h] {
			continue
		}
		seen[h] = true
		ret = append(ret, r)
	}
	return ret
}

type tmpFinder struct {
	values map[string]point
}

func (t tmpFinder) valueFor(subject string) point { return t.values[subject] }

func (rm *ruleManager) findValuesEagerly() {
	for {
		count := 0
		for subject, rules := range rm.rules {
			if _, ok := rm.known[subject]; ok {
				continue
			}
			for _, r := range rules {
				deps := r.dependencies()
				allFound := true
				for _, d := range deps {
					_, ok := rm.known[d]
					if !ok {
						allFound = false
					}
				}
				if allFound {
					rm.known[subject] = r.eval(tmpFinder{values: rm.known})
					count++
				}
			}
		}
		if count == 0 {
			break
		}
	}
}

func (rm *ruleManager) valueFor(subject string) point {
	canon := rm.am.canonical(subject)
	found, p := rm.internalValueFor(canon, map[string]bool{}, 0)
	if !found {
		panic("no value found for subject: " + subject)
	}
	return p
}

func (rm *ruleManager) internalValueFor(subject string, seen map[string]bool, depth int) (found bool, _ point) {
	if seen[subject] {
		return false, point{}
	}
	seen[subject] = true
	//defer func() { delete(seen, subject) }()
	if p, ok := rm.known[subject]; ok {
		return true, p
	}
	rules := rm.rules[subject]
	//log.Printf("%sentr: %s rules=%d", strings.Repeat("  ", depth), subject, len(rules))
	defer func() {
		//log.Printf("%sexit: %s found=%v", strings.Repeat("  ", depth), subject, found)
	}()
	for _, rule := range rules {
		depsFound := true
		for _, d := range rule.dependencies() {
			df, p := rm.internalValueFor(d, seen, depth+1)
			if df {
				rm.known[d] = p
			} else {
				depsFound = false
			}
		}
		if depsFound {
			p := rule.eval(rm)
			return true, p
		}
	}
	return false, point{}
}

func part1(r subjectValueFinder) {
	p := r.valueFor("SHOVEL")
	log.Println("Part1:", p.x, ",", p.y)
}

func part2(r subjectValueFinder) {
	p := r.valueFor("X")
	log.Println("Part2:", p.x, ",", p.y)
}

func main() {
	log.SetFlags(0)
	r := newRuleManager(input)
	part1(r)
	part2(r)
}
