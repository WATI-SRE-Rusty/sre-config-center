package registry

import (
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/types"
)

func mapService(service db.Service) types.ServiceSummary {
	return types.ServiceSummary{
		Id:             service.ID,
		Name:           service.Name,
		OwnerTeam:      service.OwnerTeam,
		DeploymentType: service.DeploymentType,
		Status:         service.Status,
	}
}

func mapEnvironment(environment db.Environment, sourceCount int64) types.EnvironmentSummary {
	return types.EnvironmentSummary{
		Id:              environment.ID,
		Name:            environment.Name,
		Stage:           environment.Stage,
		IsQaEnvironment: environment.IsQaEnvironment,
		Region:          textValue(environment.Region),
		Status:          environment.Status,
		SourceCount:     sourceCount,
	}
}

func mapSource(source db.Source, fragmentCount int64) types.SourceSummary {
	return types.SourceSummary{
		Id:               source.ID,
		SourceType:       source.SourceType,
		DisplayName:      source.DisplayName,
		NativeRef:        string(source.NativeRef),
		CurrentVersionId: textValue(source.CurrentVersionID),
		Status:           source.Status,
		FragmentCount:    fragmentCount,
	}
}

func mapFragment(fragment db.Fragment) types.FragmentSummary {
	actions := fragmentActions(fragment)
	return types.FragmentSummary{
		Id:                fragment.ID,
		FragmentKey:       fragment.FragmentKey,
		DisplayName:       fragment.DisplayName,
		FragmentType:      fragment.FragmentType,
		Editable:          fragment.Editable,
		SensitivityPolicy: string(fragment.SensitivityPolicy),
		Actions:           actions,
	}
}

func mapContent(result adapter.ReadResult) types.FragmentContent {
	return types.FragmentContent{
		Format:      result.Format,
		Rendered:    result.Rendered,
		MaskedPaths: result.MaskedPaths,
		PlainPaths:  result.PlainPaths,
	}
}

func fragmentActions(fragment db.Fragment) []string {
	actions := []string{"view_current", "view_history"}
	if fragment.Editable {
		actions = append(actions, "manage_source")
	}
	return actions
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func decodeObject(raw []byte) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, err
	}
	return object, nil
}
