package patch

import (
	"context"
	"path/filepath"

	"github.com/signoz/foundry/api/v1alpha1"
	"github.com/signoz/foundry/internal/domain"
)

// Patch applies a single patch entry to generated materials.
type Patch interface {
	// Apply applies a single patch entry to matching materials and returns the patched materials.
	Apply(ctx context.Context, materials []domain.Material, patch v1alpha1.PatchEntry) ([]domain.Material, error)
}

// MatchTarget checks if a material path matches a target pattern.
// Supports exact paths and glob patterns.
//
// Targets are written with slashes on every OS, while material paths are built with
// filepath.Join and carry backslashes on Windows, so both are compared in native form.
func MatchTarget(pattern, path string) (bool, error) {
	return filepath.Match(filepath.FromSlash(pattern), filepath.FromSlash(path))
}
