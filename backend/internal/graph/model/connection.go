package model

type Edge[T any] struct {
	Cursor string `json:"cursor"`
	Node   T      `json:"node"`
}

type Connection[T Node] struct {
	Edges           []*Edge[T] `json:"edges"`
	HasNextPage     bool       `json:"-"`
	HasPreviousPage bool       `json:"-"`
}

func (c *Connection[T]) PageInfo() *PageInfo {
	if len(c.Edges) == 0 {
		return &PageInfo{
			HasNextPage:     c.HasNextPage,
			HasPreviousPage: c.HasPreviousPage,
		}
	}
	return &PageInfo{
		HasNextPage:     c.HasNextPage,
		HasPreviousPage: c.HasPreviousPage,
		StartCursor:     &c.Edges[0].Cursor,
		EndCursor:       &c.Edges[len(c.Edges)-1].Cursor,
	}
}
