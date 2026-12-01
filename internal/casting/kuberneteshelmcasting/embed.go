package kuberneteshelmcasting

import (
	"embed"

	"github.com/signoz/foundry/internal/domain"
)

//go:embed templates/values.v0151x.yaml.gotmpl templates/values.v100.yaml.gotmpl templates/values.mcp.yaml.gotmpl
var templates embed.FS

var (
	valuesV0151xYAMLTemplate *domain.Template = domain.MustNewTemplateFromFS(templates, "templates/values.v0151x.yaml.gotmpl", domain.FormatYAML)
	valuesV100YAMLTemplate   *domain.Template = domain.MustNewTemplateFromFS(templates, "templates/values.v100.yaml.gotmpl", domain.FormatYAML)
	mcpValuesYAMLTemplate    *domain.Template = domain.MustNewTemplateFromFS(templates, "templates/values.mcp.yaml.gotmpl", domain.FormatYAML)
)
