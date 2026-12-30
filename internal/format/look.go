package format

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

//go:embed tokens.json
var named []byte

// tokens are the colours and the sizes of text, each under the name of what it
// is for. The page and the pictures of the plans both use them.
var tokens = func() (t struct {
	Colors []struct{ Key, Value, Name string }
	Sizes  []struct {
		Key, Name string
		Value     float64
	}
}) {
	if err := json.Unmarshal(named, &t); err != nil {
		panic(err)
	}
	return
}()

var (
	// What is not a colour of the picture itself: the one place where a picture names its own, an image inside it, a reference to a part of it.
	apart  = regexp.MustCompile(`--own-[\w-]+\s*:[^;}]*|url\(\\?"[^"]*"\)|data:[^"')\s]+|url\(#[^)]*\)|href="#[^"]*"|&#[0-9a-fA-F]+;`)
	colour = regexp.MustCompile(`#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{3,4})\b|\brgba?\([^)]*\)|\bhsla?\([^)]*\)`)
	plain  = regexp.MustCompile(`(?:[:,\s]|=["'])(white|black)[;}"'\s!]`)
	sized  = regexp.MustCompile(`font-size:\s*([0-9.]+)px|font:[^;}"'/` + "`" + `]*?([0-9.]+)px`)
	used   = regexp.MustCompile(`var\(--([\w-]+)`)
	number = regexp.MustCompile(`[0-9.]+`)
)

// Look names the colours and the sizes of text that a style writes by itself
// instead of using a token, with the token that comes nearest.
func Look(style string) []string {
	style, l := apart.ReplaceAllString(style, ""), []string{}
	add := func(s string) {
		if !slices.Contains(l, s) {
			l = append(l, s)
		}
	}
	found := colour.FindAllString(style, -1)
	for _, m := range plain.FindAllStringSubmatch(style, -1) {
		found = append(found, m[1])
	}
	for _, c := range found {
		near, by := tokens.Colors[0], math.Inf(1)
		for _, t := range tokens.Colors {
			if d := apartness(c, t.Value); d < by {
				near, by = t, d
			}
		}
		add(fmt.Sprintf("色 %s：最も近いトークンは「%s」var(--%s)", c, near.Name, near.Key))
	}
	for _, m := range sized.FindAllStringSubmatch(style, -1) {
		px, _ := strconv.ParseFloat(m[1]+m[2], 64)
		near := slices.MinFunc(tokens.Sizes, func(a, b struct {
			Key, Name string
			Value     float64
		}) int {
			return int(100 * (math.Abs(a.Value-px) - math.Abs(b.Value-px)))
		})
		add(fmt.Sprintf("文字の大きさ %s%spx：最も近いトークンは「%s」var(--%s)", m[1], m[2], near.Name, near.Key))
	}
	return l
}

// unnamed tells which names of tokens a picture that stands alone uses though
// no token has them: what they colour would be black.
func unnamed(picture string) []string {
	l := []string{}
	for _, m := range used.FindAllStringSubmatch(picture, -1) {
		known := func(t struct{ Key, Value, Name string }) bool { return t.Key == m[1] }
		if s := fmt.Sprintf("var(--%s)：この名前の色はない。tokens.md の名前を使う", m[1]); !slices.ContainsFunc(tokens.Colors, known) && !slices.Contains(l, s) {
			l = append(l, s)
		}
	}
	return l
}

// Looks tells the same for each picture of a plan or a principle.
func Looks(collection string, doc any) []string {
	l := []string{}
	if collection == "product" {
		var p struct {
			List []struct{ Name, Pic string }
		}
		if b, err := json.Marshal(doc); err == nil && json.Unmarshal(b, &p) == nil {
			for _, x := range p.List {
				for _, s := range append(Look(x.Pic), unnamed(x.Pic)...) {
					l = append(l, fmt.Sprintf("原則「%s」の絵 の %s", x.Name, s))
				}
			}
		}
		return l
	}
	if collection != "plans" {
		return l
	}
	var plan struct {
		Answers []struct{ Name, Picture string }
	}
	if b, err := json.Marshal(doc); err != nil || json.Unmarshal(b, &plan) != nil {
		return l
	}
	for _, a := range plan.Answers {
		for _, s := range Look(a.Picture) {
			l = append(l, fmt.Sprintf("案「%s」の完成イメージ の %s", a.Name, s))
		}
	}
	return l
}

// apartness is how different two colours look (the distance in CIELAB). One
// that lets something through is far from one that does not.
func apartness(a, b string) float64 {
	x, y := lab(a), lab(b)
	d := math.Hypot(math.Hypot(x[0]-y[0], x[1]-y[1]), x[2]-y[2])
	if (x[3] < 1) != (y[3] < 1) {
		return d + 1000
	}
	return d + 50*math.Abs(x[3]-y[3])
}

func lab(c string) [4]float64 {
	v := [4]float64{0, 0, 0, 1}
	switch h := strings.TrimPrefix(c, "#"); {
	case c == "white":
		v = [4]float64{1, 1, 1, 1}
	case c == "black":
	case h != c:
		if len(h) < 6 {
			s := ""
			for _, r := range h {
				s += string(r) + string(r)
			}
			h = s
		}
		for i := 0; i*2 < len(h); i++ {
			n, _ := strconv.ParseUint(h[i*2:i*2+2], 16, 8)
			v[i] = float64(n) / 255
		}
	default:
		for i, s := range number.FindAllString(c, 4) {
			n, _ := strconv.ParseFloat(s, 64)
			switch {
			case i == 3:
				v[3] = n
			case strings.HasPrefix(c, "hsl"):
				v[i] = n / map[bool]float64{true: 360, false: 100}[i == 0]
			default:
				v[i] = n / 255
			}
		}
		if strings.HasPrefix(c, "hsl") {
			h, s, l := v[0], v[1], v[2]
			for i, k := range []float64{0, 8, 4} {
				at := math.Mod(k+h*12, 12)
				v[i] = l - s*math.Min(l, 1-l)*math.Max(-1, math.Min(math.Min(at-3, 9-at), 1))
			}
		}
	}
	for i := range 3 {
		if v[i] > .04045 {
			v[i] = math.Pow((v[i]+.055)/1.055, 2.4)
		} else {
			v[i] /= 12.92
		}
	}
	f := func(t float64) float64 {
		if t > .008856 {
			return math.Cbrt(t)
		}
		return 7.787*t + 16./116
	}
	x, y, z := f((.4124*v[0]+.3576*v[1]+.1805*v[2])/.9505), f(.2126*v[0]+.7152*v[1]+.0722*v[2]), f((.0193*v[0]+.1192*v[1]+.9505*v[2])/1.089)
	return [4]float64{116*y - 16, 500 * (x - y), 200 * (y - z), v[3]}
}
