package rules

import (
	"cmp"
	"math"
	"slices"
)

// What finished work usually takes is told by the last few works, and only once
// there are enough of them. From much times as much on, a work stands out.
const (
	recent = 10
	enough = 5
	much   = 2.0
	// share is the part of what is above the usual from which on it is a cause too.
	share = 0.25
)

// Amount is what one work took, for each of its items. What isn't known is 0.
type Amount struct {
	// Total is what the conversations used, and the checks outside of them.
	Total float64 `json:"total,omitempty"`
	// Used is the part of the conversations, and Checks the one of the checks.
	Used     float64 `json:"used,omitempty"`
	Checks   float64 `json:"checks,omitempty"`
	Requests float64 `json:"requests,omitempty"`
	// Each is what one request took.
	Each  float64 `json:"each,omitempty"`
	Plan  float64 `json:"plan,omitempty"`
	Build float64 `json:"build,omitempty"`
	After float64 `json:"after,omitempty"`
}

// Load compares a finished work with the usual one.
type Load struct {
	Amount
	// Runs is how often there were checks outside of the conversations.
	Runs float64 `json:"runs,omitempty"`
	// Part says that Total is at least so much: what the conversations used isn't known.
	Part bool `json:"part,omitempty"`
	// Items are those done in one work.
	Items []string `json:"items"`
	// Times is how many times the usual amount it took: of tokens, or of requests
	// where its tokens aren't known.
	Times float64 `json:"times,omitempty"`
	By    string  `json:"by,omitempty"`
	// Heavy tells that it stands out among the last works.
	Heavy bool `json:"heavy,omitempty"`
	// Cause is what there was more of, requests, each or checks, and CauseTimes how many times as much.
	Cause      string  `json:"cause,omitempty"`
	CauseTimes float64 `json:"causeTimes,omitempty"`
	// Also says that the checks are a cause beside another one.
	Also bool `json:"also,omitempty"`
	// Redone tells that its checks were run again and again, and used far more
	// than usual, although the whole work may not stand out.
	Redone bool `json:"-"`
	doneAt int64
}

// Loads compares the finished works with the usual one, the newest first.
func (s *State) Loads() (usual Amount, l []Load) {
	l = []Load{}
	told := map[string]bool{}
	for _, e := range s.Entries {
		u, st := e.Usage, s.Sent[e.ID]
		if u == nil || st == nil || st.State != "done" || e.Merged != nil {
			continue
		}
		n := Load{Items: []string{e.ID}, doneAt: st.DoneAt}
		for _, w := range u.With {
			if w != e.ID {
				n.Items = append(n.Items, w)
			}
		}
		slices.Sort(n.Items[1:])
		each := float64(len(n.Items))
		n.Used = float64(u.Used) / each
		for _, t := range u.Talks {
			n.Plan += float64(t.Plan) / each
			n.Build += float64(t.Build) / each
			n.After += float64(t.After) / each
			n.Checks += float64(t.Checks) / each
			n.Runs += float64(t.Runs) / each
		}
		if n.Requests = n.Plan + n.Build + n.After; n.Requests > 0 {
			n.Each = n.Used / n.Requests
		}
		n.Total, n.Part = n.Used+n.Checks, n.Used == 0 && n.Checks > 0
		if n.Total > 0 || n.Requests > 0 {
			l = append(l, n)
		}
	}
	slices.SortStableFunc(l, func(a, b Load) int { return cmp.Compare(b.doneAt, a.doneAt) })
	// Items done in one work may each tell it: it counts once.
	l = slices.DeleteFunc(l, func(n Load) bool {
		if told[n.Items[0]] {
			return true
		}
		for _, id := range n.Items {
			told[id] = true
		}
		return false
	})
	last := l[:min(len(l), recent)]
	usual = Amount{
		middle(last, func(n Load) float64 {
			if n.Part {
				return 0
			}
			return n.Total
		}), middle(last, func(n Load) float64 { return n.Used }), typical(last, func(n Load) float64 { return n.Checks }), middle(last, func(n Load) float64 { return n.Requests }), middle(last, func(n Load) float64 { return n.Each }),
		middle(last, func(n Load) float64 { return n.Plan }), middle(last, func(n Load) float64 { return n.Build }), middle(last, func(n Load) float64 { return n.After }),
	}
	for i := range l {
		n := &l[i]
		requests, each := times(n.Requests, usual.Requests), times(n.Each, usual.Each)
		if n.Times, n.By = times(n.Total, usual.Total), "used"; n.Part && n.Times < requests || n.Times == 0 {
			n.Times, n.By = requests, "requests"
		}
		if n.Times == 0 {
			n.By = ""
		}
		n.Heavy = i < recent && n.Times >= much
		if n.CauseTimes = max(requests, each); n.CauseTimes > 0 {
			n.Cause = "requests"
			if each > requests {
				n.Cause = "each"
			}
		}
		// The checks are the cause where most of what is above the usual is theirs.
		if more := n.Checks - usual.Checks; usual.Total > 0 && more > 0 && more > n.Used-usual.Used {
			n.Cause, n.CauseTimes = "checks", times(n.Checks, usual.Checks)
		} else if usual.Total > 0 && more >= share*(n.Total-usual.Total) && more > 0 {
			n.Also = true
		}
		n.Redone = i < recent && n.Runs > 1 && times(n.Checks, usual.Checks) >= much
	}
	return usual, l
}

// Usual is the last works together, and every finished one beside them.
type Usual struct {
	Amount
	Works []Load `json:"works"`
	// Time is how long their checks took.
	Time Paces `json:"time"`
}

func times(n, usual float64) float64 {
	if n == 0 || usual == 0 {
		return 0
	}
	return math.Round(n/usual*100) / 100
}

// typical is the median with the works that had none of it.
func typical(l []Load, of func(Load) float64) float64 {
	all := []float64{}
	for _, n := range l {
		all = append(all, of(n))
	}
	return median(all)
}

// middle is the median of what is known, or 0 where too little is.
func middle(l []Load, of func(Load) float64) float64 {
	known := []float64{}
	for _, n := range l {
		if v := of(n); v > 0 {
			known = append(known, v)
		}
	}
	return median(known)
}

func median(known []float64) float64 {
	if len(known) < enough {
		return 0
	}
	slices.Sort(known)
	m := len(known) / 2
	if len(known)%2 == 0 {
		return (known[m-1] + known[m]) / 2
	}
	return known[m]
}
