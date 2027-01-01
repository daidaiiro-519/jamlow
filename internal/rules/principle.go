package rules

import (
	"fmt"
	"slices"
)

// Limit is how many principles a product has at most, so that every work can
// be checked against all of them.
const Limit = 10

// Principle is what every work on the product keeps to, or the proposal of
// one. Only the person's press sets Added; Off ends either, and Into names the
// principle that took its place. With names the one a proposal is merged with.
type Principle struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Short string `json:"short"`
	Text  string `json:"text,omitempty"`
	// Aim is what it brings about for the people who use the product, First what
	// comes first where two things conflict, Never what would undo the aim. Scenes
	// are the places of the product it decides, three at least.
	Aim    string   `json:"aim,omitempty"`
	First  string   `json:"first,omitempty"`
	Never  string   `json:"never,omitempty"`
	Scenes []string `json:"scenes,omitempty"`
	Pic    string   `json:"pic,omitempty"`
	Group  string   `json:"group,omitempty"`
	From   string   `json:"from,omitempty"`
	// Also are the other remarks that led to the same principle.
	Also  []string `json:"also,omitempty"`
	With  string   `json:"with,omitempty"`
	At    int64    `json:"at"`
	Added int64    `json:"added,omitempty"`
	Off   int64    `json:"off,omitempty"`
	Into  string   `json:"into,omitempty"`
}

// Principles is the document that holds them, those no longer used included.
type Principles struct {
	List   []Principle `json:"list"`
	Groups []Group     `json:"groups,omitempty"`
}

// Group is a heading the screen shows principles under, with what they bring about.
type Group struct {
	Name  string `json:"name"`
	Means string `json:"means"`
}

// Active tells whether the work has to keep to it.
func (p Principle) Active() bool { return p.Added > 0 && p.Off == 0 }

// Open tells whether it waits for the person.
func (p Principle) Open() bool { return p.Added == 0 && p.Off == 0 }

// Remarks are all the remarks it was made from.
func (p Principle) Remarks() []string {
	if p.From == "" {
		return p.Also
	}
	return append([]string{p.From}, p.Also...)
}

// Shares tells whether both were made from the same remark.
func (p Principle) Shares(o Principle) bool {
	return slices.ContainsFunc(p.Remarks(), func(id string) bool { return slices.Contains(o.Remarks(), id) })
}

// Active lists the principles in use.
func (p *Principles) Active() []Principle {
	if p == nil {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(p.List), func(x Principle) bool { return !x.Active() })
}

// Principle adds a proposal to the principles, leaves it out, or ends one in use. One that is
// merged with another takes its place, so that their number stays the same.
func (s *State) Principle(id, what string, t int64) Command {
	if s.Principles == nil {
		return no("原則の追加案がありません。")
	}
	list := slices.Clone(s.Principles.List)
	if what == "all" {
		return s.allPrinciples(list, t)
	}
	at := func(id string) int { return slices.IndexFunc(list, func(p Principle) bool { return p.ID == id }) }
	i := at(id)
	if i < 0 {
		return no("原則の追加案がありません。")
	}
	p := &list[i]
	if what == "end" {
		if !p.Active() {
			return no("この原則は、使用中ではありません。")
		}
		p.Off = t
		return Command{Text: "原則「" + p.Name + "」の使用をやめます。", Writes: []Write{update("product/principles", Doc{"list": list})}}
	}
	if !p.Open() {
		return no("この追加案は、対応済みです。")
	}
	text, old := "「"+p.Name+"」を原則に追加します。", at(p.With)
	// One that takes the place of a principle made from the same remark changes it.
	change := old >= 0 && list[old].Active() && p.Shares(list[old])
	switch what {
	case "add":
		if old >= 0 && list[old].Active() {
			list[old].Off, list[old].Into = t, p.ID
			text = "「" + list[old].Name + "」を、「" + p.Name + "」に統合します。"
			if change {
				text = "原則「" + list[old].Name + "」を、「" + p.Name + "」に変更します。"
			}
		} else if len(s.Principles.Active()) >= Limit {
			return no(fmt.Sprintf("原則は%d件までです。今ある原則と統合する案に変更してください。", Limit))
		}
		p.Added = t
	case "decline":
		p.Off = t
		text = "「" + p.Name + "」を原則に追加しません。"
		if change {
			text = "原則「" + list[old].Name + "」を変更しません。"
		}
	default:
		return no("この操作はありません。")
	}
	return Command{Text: text, Writes: []Write{update("product/principles", Doc{"list": list})}}
}

// allPrinciples adds every proposal that waits, as one press.
func (s *State) allPrinciples(list []Principle, t int64) Command {
	n := 0
	for i := range list {
		if p := &list[i]; p.Open() {
			// One that changes a principle takes its place, as when it is added alone.
			if o := slices.IndexFunc(list, func(x Principle) bool { return x.ID == p.With && x.Active() }); o >= 0 {
				list[o].Off, list[o].Into = t, p.ID
			}
			p.Added = t
			n++
		}
	}
	if n == 0 {
		return no("原則の追加案がありません。")
	}
	if len((&Principles{List: list}).Active()) > Limit {
		return no(fmt.Sprintf("原則は%d件までです。追加しない案を外してください。", Limit))
	}
	return Command{Text: fmt.Sprintf("%d件を原則に追加します。", n), Writes: []Write{update("product/principles", Doc{"list": list})}}
}
