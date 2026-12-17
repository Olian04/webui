package ir

// Walk calls visit on n and then on every node under it, a parent before its children, in the
// order a page shows them. A tab that is not selected is still visited: this is about what a page
// declares, not what it is showing. A nil n visits nothing.
func Walk(n Node, visit func(Node)) {
	if n == nil {
		return
	}
	visit(n)
	for _, c := range n.Children() {
		Walk(c, visit)
	}
}

// Markdowns is every markdown panel under n, in the order the page shows them.
func Markdowns(n Node) []*Markdown {
	var out []*Markdown
	Walk(n, func(n Node) {
		if m, ok := n.(*Markdown); ok {
			out = append(out, m)
		}
	})
	return out
}

// Itemses is every list of items under n, in the order the page shows them.
func Itemses(n Node) []*Items {
	var out []*Items
	Walk(n, func(n Node) {
		if i, ok := n.(*Items); ok {
			out = append(out, i)
		}
	})
	return out
}

// Editors is every code editor under n, in the order the page shows them: a form that is one, and a field of a form that is a Code with a Store.
func Editors(n Node) []*Editor {
	var out []*Editor
	Walk(n, func(n Node) {
		f, ok := n.(*Form)
		if !ok {
			return
		}
		if f.Editor != nil {
			out = append(out, f.Editor)
		}
		for fld := range Flatten(f.Fields) {
			if fld.Code != nil {
				out = append(out, fld.Code)
			}
		}
	})
	return out
}
