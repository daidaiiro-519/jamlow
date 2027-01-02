package page

import (
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/rules"
	"github.com/daidaiiro-519/jamlow/internal/tools"
)

// Begun is what a command of the person comes to, before anything is done.
type Begun struct {
	tools.Plain
	// Say is what to do now.
	Say string `json:"say" jsonschema:"do this now"`
	// Fits are the items it can begin with, Others those it can't.
	Fits   []Fit `json:"fits,omitempty" jsonschema:"items at the stage of this command"`
	Others []Fit `json:"others,omitempty" jsonschema:"items at another stage: where the person means one of these, change nothing, tell its status and say, and offer the commands in next"`
}

// Fit is an item as a command finds it.
type Fit struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Say    string `json:"say"`
	// Next are the commands that fit its stage.
	Next []string `json:"next,omitempty"`
}

// Commanded tells where one of the six commands begins: with these items, or
// without any with those that stand at its stage.
func (p *Page) Commanded(name string, ids []string) (*Begun, string) {
	c, is := tools.Commanded(name)
	if !is {
		return nil, "「" + name + "」というコマンドはありません。使用できるコマンド：/" + strings.Join(tools.Names(), "、/")
	}
	b := &Begun{Plain: c.Plain}
	facts := p.rules.Facts(0)
	for _, i := range p.List(ids...) {
		x := facts.Items[i.ID]
		over := x.Stage == rules.Finished || x.Stage == rules.Out || x.Stage == rules.Replaced
		if over && len(ids) == 0 {
			continue
		}
		fits, say := p.fits(c.Name, i.ID, x)
		f := Fit{ID: i.ID, Title: i.Title, Status: x.Status, Say: say, Next: commandsAt(x.Stage, len(i.Plans))}
		if fits {
			f.Next = nil
			b.Fits = append(b.Fits, f)
		} else {
			b.Others = append(b.Others, f)
		}
	}
	fresh := "人の言葉が、どのアイテムにもない新しい要望なら、その要望を保存し、「要望の確認」から始める。"
	switch new := c.Name == "dig" || c.Name == "jam"; {
	case len(ids) > 0 && len(b.Fits)+len(b.Others) < len(ids):
		b.Say = "見つからないIDがある。list の items で、対象のアイテムを確かめる。"
	case len(b.Fits) == 1 && (len(ids) > 0 || !new):
		b.Say = "「" + b.Fits[0].Title + "」で始める。" + b.Fits[0].Say
	case c.Name == "tune" && len(ids) == 0:
		b.Say = "人の言葉に合う作り方のアイテムがあれば、それで始める。なければ、details/data/usage.md に従って、最近の作業のデータから調べる。"
	case len(b.Fits) > 0 && new:
		b.Say = "人の言葉に合うアイテムが1つなら、それで始める。" + fresh + "言葉がないか、2つ以上に合うときは、名前と段階を並べて、人に選んでもらう。"
	case len(b.Fits) > 1:
		b.Say = "人の言葉に合うアイテムが1つなら、それで始める。言葉がないか、2つ以上に合うときは、名前と段階を並べて、人に選んでもらう。"
	case new && len(ids) == 0:
		b.Say = fresh + "言葉がなければ、何に困っているかを聞く。"
	case len(b.Others) > 0:
		b.Say = "この段階のアイテムがないので、始めない。人の言葉に合うアイテムの段階と、次に使えるコマンドを伝える。"
	default:
		b.Say = "アイテムがないので、始めない。困りごとの整理は /dig、案の作成は /jam で始められると伝える。"
	}
	return b, ""
}

// commandsAt are the commands that fit an item at this stage.
func commandsAt(stage string, plans int) []string {
	switch stage {
	case rules.Planning:
		if plans > 1 {
			return []string{"/dig", "/jam", "/mix"}
		}
		return []string{"/dig", "/jam"}
	case rules.Choosing:
		if plans > 1 {
			return []string{"/mix", "/jam"}
		}
		return []string{"/jam"}
	case rules.Making:
		return []string{"/flow"}
	case rules.Checking, rules.Finished:
		return []string{"/live"}
	}
	return nil
}

// fits tells whether a command fits an item, and what to do with it.
func (p *Page) fits(name, id string, x rules.Situation) (bool, string) {
	w, plans := p.rules.Doing[id], 0
	if s := p.rules.Words[id]; s != nil {
		plans = len(s.Answers)
	}
	begin, step := "work の begin で始める。", ""
	if g := p.going(); slices.ContainsFunc(g, func(g Going) bool { return g.ID == id }) {
		step = w.Steps[w.Step]
		begin = "「" + step + "」の段階の途中なので、begin をやり直さず、続きから進める。"
	}
	before := x.Stage == rules.Planning || x.Stage == rules.Choosing
	switch {
	case x.Stage == rules.Out || x.Stage == rules.Replaced:
		return false, "このアイテムは終了している。戻すと人が伝えたら、press の restore を使う。"
	case name == "tune":
		return true, "このアイテムの作業を、details/data/usage.md に従って振り返り、作り方の案にする。"
	case name == "live" && x.Stage == rules.Finished:
		return true, "届けた後の様子を確かめ、結果を返信する。直す物があれば、新しいアイテムとして提案する。"
	case x.Stage == rules.Finished:
		return name == "dig" || name == "jam", "このアイテムは完了している。変えたいことがあれば、新しい要望として、「要望の確認」から始める。"
	case name == "dig" && before:
		return true, begin + "「要望の確認」が終わったら、案は作らずに、まとめた内容を返信し、work の wait で人の返事を待つ。"
	case name == "jam" && before:
		return true, begin + "案の比較まで続け、compare の後に、採用するかどうかを聞く。"
	case name == "mix" && before && plans > 1:
		return true, "新しい段階は始めずに、details/members/mix.md の基準で今ある案を比べ、違い、おすすめ、まとめ方を返信する。案は増やさない。"
	case name == "mix" && before && plans == 1:
		return false, "比べる案が1つしかない。今の案の弱い所を示し、/jam で案を増やせると伝える。"
	case name == "mix" && before:
		return false, "まだ案がない。/jam で案を作れると伝える。"
	case name == "flow" && x.Stage == rules.Planning:
		return false, "まだ採用していないので、作らない。/jam で案を仕上げ、採用すると始められると伝える。"
	case name == "flow" && x.Stage == rules.Choosing:
		return false, "まだ採用していないので、作らない。案とおすすめを示し、どの案を採用するかを聞く。"
	case name == "live" && before:
		return false, "まだ作っていないので、確かめられない。今の段階を伝え、/jam で案を仕上げられると伝える。"
	case name == "jam" && x.Stage == rules.Making:
		return false, "採用済み。続きを作る（/flow）か、採用を取り消して案を見直すかを聞く。"
	case x.Stage == rules.Making:
		if s := p.rules.Facts(0).Starts[id]; !s.Ready() && name == "flow" {
			return false, "開始の条件がそろっていない（" + strings.TrimSuffix(s.Line, "。") + "）。待たずに始めると人が伝えたら、press の resume を使う。"
		}
		if name == "flow" {
			return true, begin + "検証まで続け、finish の後に、受け入れるかどうかを聞く。"
		}
		if name == "live" && (x.Checks || strings.Contains(step, "検証")) {
			return true, begin + "条件ごとの結果を返信する。直す物があれば、直さずに伝え、/flow で直せると伝える。"
		}
		return false, "採用した案を作っている段階。/flow で続きを作れると伝える。"
	case x.Stage == rules.Checking && name == "live":
		return true, "受け入れ条件を1つずつ動かして確かめ、条件ごとの結果を返信する。作り直しはしない。受け入れるかどうかは人に聞く。"
	case x.Stage == rules.Checking:
		return false, "結果の受け入れを待っている。条件ごとの結果を示し、受け入れるか、差し戻すかを聞く。"
	}
	return false, ""
}

// Ahead tells what can be done with an item after an operation was refused.
func (p *Page) Ahead(tool, id string) []string {
	return append(p.stands(id), tools.Of(tool).Next)
}

// quoted are the names of the plans.
func quoted(w *rules.Words) (s string) {
	for _, a := range w.Answers {
		s += "「" + a.Name + "」"
	}
	return s
}

// stands tells the stage of an item, and the operations that fit it.
func (p *Page) stands(id string) (l []string) {
	if p.data["items"][id] != nil {
		x := p.rules.Situation(id, 0)
		n := 0
		if s := p.rules.Words[id]; s != nil {
			n = len(s.Answers)
		}
		say := "「" + field(p.data["items"][id], "title") + "」は「" + x.Status + "」の段階です。"
		switch x.Stage {
		case rules.Planning:
			say += "案ができて照合（compare）が済むと、人が採用できます。"
		case rules.Choosing:
			say += "案は、" + quoted(p.rules.Words[id]) + "です。どれを採用するかを人に聞き、答えを press の adopt（id、name）で記録します。"
		case rules.Making:
			if s := p.rules.Facts(0).Starts[id]; !s.Ready() {
				say += strings.TrimSuffix(s.Line, "。") + "します。人が待たずに始めると伝えたら、press の resume を使います。"
			} else if w := p.rules.Doing[id]; w != nil && (w.Wait == nil || !w.Wait.Begin) && w.Step < len(w.Steps) {
				say += "「" + w.Steps[w.Step] + "」の途中です。次の段階は work の next、すべての条件を検証したら finish です。"
			} else {
				say += "work の begin で始めます。"
			}
		case rules.Checking:
			say += "受け入れるか、差し戻すかを人に聞き、答えを press の step（accept か refuse）で記録します。"
		case rules.Finished:
			say += "変えたいことは、propose で新しいアイテムにします。"
		default:
			say += "人が戻すと伝えたら、press の restore を使います。"
		}
		if c := commandsAt(x.Stage, n); c != nil {
			say += "使えるコマンド：" + strings.Join(c, "、") + "。"
		}
		l = append(l, say)
	}
	return l
}
