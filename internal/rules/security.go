package rules

import "slices"

// Security is what the daily check for known vulnerabilities found. Asked is
// when the person started it.
type Security struct {
	Asked int64        `json:"asked"`
	List  []Vulnerable `json:"list"`
}

// Vulnerable is a technology in use whose version has a known vulnerability.
// Hit means that it affects the product, URL is the pull request that mends
// it, and Merge is when the person approved that. The other fields are only
// carried, because a list is written as a whole.
type Vulnerable struct {
	Name    string   `json:"name"`
	Version string   `json:"version"`
	Fixed   string   `json:"fixed,omitempty"`
	Hit     bool     `json:"hit"`
	Why     string   `json:"why"`
	IDs     []string `json:"ids,omitempty"`
	Check   string   `json:"check,omitempty"`
	URL     string   `json:"url,omitempty"`
	Merge   int64    `json:"merge,omitempty"`
}

// Guard asks Claude to check the technologies in use every day. Once is
// enough: it stays noted from then on.
func (s *State) Guard(t int64) Command {
	if s.Security != nil && s.Security.Asked > 0 {
		return no("毎日の検査は開始済みです。")
	}
	return Command{Text: "使用中の技術の脆弱性を、毎日検査します。", Writes: []Write{{"set", "product/security", Doc{"asked": t}}}}
}

// Mend approves the merge of the change that mends one technology.
func (s *State) Mend(name string, t int64) Command {
	if s.Security == nil {
		return no("マージする修正がありません。")
	}
	list := slices.Clone(s.Security.List)
	i := slices.IndexFunc(list, func(v Vulnerable) bool { return v.Name == name && v.Hit && v.URL != "" })
	if i < 0 {
		return no("マージする修正がありません。")
	}
	if list[i].Merge > 0 {
		return no("マージの依頼は送信済みです。")
	}
	list[i].Merge = t
	return Command{Text: name + "の脆弱性の修正をマージします。", Writes: []Write{update("product/security", Doc{"list": list})}}
}
