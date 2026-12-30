package rules

// Update is a newer version of the page that the plugin brings. Asked is when
// the person wanted it.
type Update struct {
	Version string `json:"version"`
	Asked   int64  `json:"asked"`
}

// Renew asks Claude to put the newer version in place. Once is enough: it
// stays noted until Claude has done it.
func (s *State) Renew(t int64) Command {
	if s.Update == nil {
		return no("新しいバージョンはありません。")
	}
	if s.Update.Asked > 0 {
		return no("更新の依頼は送信済みです。")
	}
	return Command{Text: "Jamlowを" + s.Update.Version + "に更新します。", Writes: []Write{update("product/update", Doc{"asked": t})}}
}
