package web

type ResultSet []any

func (r ResultSet) Append(items ...any) ResultSet {
	return append(r, items...)
}
