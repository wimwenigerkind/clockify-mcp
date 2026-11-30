package clockify

import "testing"

func TestQuery(t *testing.T) {
	archived := false
	size := 1000000
	in := struct {
		WorkspaceID string   `json:"workspaceId,omitempty"`
		Name        string   `json:"name,omitempty"`
		Archived    *bool    `json:"archived,omitempty"`
		PageSize    *int     `json:"page-size,omitempty"`
		IDs         []string `json:"ids,omitempty"`
		Unset       *int     `json:"unset,omitempty"`
	}{"w1", "", &archived, &size, []string{"a", "b"}, nil}

	q, err := Query(in, "workspaceId")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := q.Encode(), "archived=false&ids=a&ids=b&page-size=1000000"; got != want {
		t.Errorf("query = %s, want %s", got, want)
	}
}
