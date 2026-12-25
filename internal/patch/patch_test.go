package patch

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMatchTarget(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		path    string
		want    bool
	}{
		{"exact match", "test.yaml", "test.yaml", true},
		{"full path match", "deployment/compose.yaml", "deployment/compose.yaml", true},
		{"basename does not match full path", "compose.yaml", "deployment/compose.yaml", false},
		{"glob match", "*.yaml", "test.yaml", true},
		{"glob no match", "*.json", "test.yaml", false},
		{"prefix glob", "clickhouse-*.yaml", "clickhouse-shard-0.yaml", true},
		{"path glob", "deployment/*.yaml", "deployment/compose.yaml", true},
		{"no match", "other.yaml", "test.yaml", false},
		{"slash target matches native path", "deployment/compose.yaml", filepath.Join("deployment", "compose.yaml"), true},
		{"slash glob matches native path", "deployment/*.yaml", filepath.Join("deployment", "compose.yaml"), true},
		{"native target matches native path", filepath.Join("deployment", "compose.yaml"), filepath.Join("deployment", "compose.yaml"), true},
		{"glob does not cross directories", "deployment/*.yaml", filepath.Join("deployment", "ingester", "ingester.yaml"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MatchTarget(tt.pattern, tt.path)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
