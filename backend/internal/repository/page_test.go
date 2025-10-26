package repository

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/maku693/gql-sub/backend/internal/entity"
)

type dummyEntity string

func (d dummyEntity) ToEntity() string {
	return string(d)
}

func Test_buildPage(t *testing.T) {
	dummyRows := []dummyEntity{"item1", "item2", "item3", "item4", "item5"}
	type args struct {
		wantLenItems int
		direction    paginationDirection
	}
	tests := []struct {
		name string
		args args
		rows []dummyEntity
		want *entity.Page[string]
	}{
		{
			"forward pagination without has next",
			args{
				wantLenItems: 5,
				direction:    paginationDirectionForward,
			},
			dummyRows,
			&entity.Page[string]{
				Entities:    []string{"item1", "item2", "item3", "item4", "item5"},
				HasNext:     false,
				HasPrevious: false,
			},
		},
		{
			"forward pagination with has next",
			args{
				wantLenItems: 3,
				direction:    paginationDirectionForward,
			},
			dummyRows,
			&entity.Page[string]{
				Entities:    []string{"item1", "item2", "item3"},
				HasNext:     true,
				HasPrevious: false,
			},
		},
		{
			"backward pagination without has previous",
			args{
				wantLenItems: 5,
				direction:    paginationDirectionBackward,
			},
			dummyRows,
			&entity.Page[string]{
				Entities:    []string{"item1", "item2", "item3", "item4", "item5"},
				HasNext:     false,
				HasPrevious: false,
			},
		},
		{
			"backward pagination with has previous",
			args{
				wantLenItems: 3,
				direction:    paginationDirectionBackward,
			},
			dummyRows,
			&entity.Page[string]{
				Entities:    []string{"item3", "item4", "item5"},
				HasNext:     false,
				HasPrevious: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildPage(tt.args.direction, tt.args.wantLenItems, tt.rows)
			if diff := cmp.Diff(got, tt.want); diff != "" {
				t.Errorf("buildPage() = %v, want %v, diff %v", got, tt.want, diff)
			}
		})
	}
}
