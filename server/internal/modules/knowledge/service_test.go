package knowledge

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreatesCycle(t *testing.T) {
	edges := []Relation{{SourceID: 1, TargetID: 2}, {SourceID: 2, TargetID: 3}}
	assert.True(t, CreatesCycle(edges, 3, 1), "3→1 closes 1→2→3")
	assert.True(t, CreatesCycle(edges, 2, 1))
	assert.False(t, CreatesCycle(edges, 1, 3), "shortcut edge is fine")
	assert.False(t, CreatesCycle(edges, 4, 1))
}

func TestTags(t *testing.T) {
	assert.Equal(t, "go,并发", JoinTags([]string{" go ", "并发", "go", "", ","}))
	assert.Equal(t, []string{"go", "并发"}, SplitTags("go, 并发,"))
	assert.Equal(t, []string{}, SplitTags(""))
}
