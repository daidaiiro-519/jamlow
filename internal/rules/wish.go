package rules

// waiting are the wishes about an item that nobody has answered yet.
func (s *State) waiting(id string) []*Wish {
	l := []*Wish{}
	for _, w := range s.Wishes {
		if w.Of == id && !w.Done && w.Answered == 0 && w.Off == 0 {
			l = append(l, w)
		}
	}
	return l
}

// TakeBack withdraws every wish that holds up an item, which then stands where
// it stood before they were sent.
func (s *State) TakeBack(id string, t int64) Command {
	l := s.waiting(id)
	if len(l) == 0 {
		return no("対応中の要望はありません。")
	}
	c := Command{Text: "「" + s.title(id) + "」への要望を取り消します。"}
	for _, w := range l {
		c.Text += "\n要望：" + w.Said
		c.Writes = append(c.Writes, update("wishes/"+w.ID, Doc{"off": t}))
	}
	return c
}
