package resources

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/cloudquery/plugin-sdk/v4/message"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	cqtypes "github.com/cloudquery/plugin-sdk/v4/types"

	"github.com/infobloxopen/ibcq-source-wiz/internal/wiz"
)

func init() {
	registerResolver("wiz_kubernetes_clusters", resolveInventory("KUBERNETES_CLUSTER"))
	registerResolver("wiz_container_images", resolveInventory("CONTAINER_IMAGE"))
	registerResolver("wiz_containers", resolveInventory("CONTAINER"))
}

func KubernetesClusters() *schema.Table {
	return &schema.Table{
		Name: "wiz_kubernetes_clusters",
		Columns: schema.ColumnList{
			schema.Column{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true, PrimaryKeyComponent: true},
			schema.Column{Name: "external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "name", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "status", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "cloud_platform", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "subscription_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "region", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "raw_json", Type: cqtypes.ExtensionTypes.JSON},
		},
	}
}

func ContainerImages() *schema.Table {
	return &schema.Table{
		Name: "wiz_container_images",
		Columns: schema.ColumnList{
			schema.Column{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true, PrimaryKeyComponent: true},
			schema.Column{Name: "external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "name", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "image", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "image_tag", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "registry", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "cluster_external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "status", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "raw_json", Type: cqtypes.ExtensionTypes.JSON},
		},
	}
}

func Containers() *schema.Table {
	return &schema.Table{
		Name: "wiz_containers",
		Columns: schema.ColumnList{
			schema.Column{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true, PrimaryKeyComponent: true},
			schema.Column{Name: "external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "name", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "image_external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "cluster_external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "cluster_name", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "runtime", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "status", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "raw_json", Type: cqtypes.ExtensionTypes.JSON},
		},
	}
}

// resolveInventory returns a resolver that uses graphSearch to page through a given resource type.
// Supports project filtering via the Querier's ProjectIDs().
func resolveInventory(resourceType string) ResolverFunc {
	return func(ctx context.Context, q Querier, table *schema.Table, res chan<- message.SyncMessage) error {
		var after string
		pageSize := q.PageSize()

		for {
			if err := ctx.Err(); err != nil {
				return err
			}

			queryInput := map[string]any{
				"type": []string{resourceType},
			}

			// Apply project filter if configured
			if pids := q.ProjectIDs(); len(pids) > 0 {
				queryInput["where"] = map[string]any{
					"projectId": map[string]any{"EQUALS": pids},
				}
			}

			variables := map[string]any{
				"first":           pageSize,
				"fetchTotalCount": after == "",
				"query":           queryInput,
			}
			if after != "" {
				variables["after"] = after
			}

			data, err := q.Query(ctx, wiz.GraphInventoryQuery, variables)
			if err != nil {
				return fmt.Errorf("querying %s inventory: %w", resourceType, err)
			}

			var resp wiz.GraphSearchResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				return fmt.Errorf("parsing %s inventory response: %w", resourceType, err)
			}

			if len(resp.GraphSearch.Nodes) == 0 {
				break
			}

			record, err := buildInventoryRecord(table, resp.GraphSearch.Nodes)
			if err != nil {
				return fmt.Errorf("building %s record: %w", resourceType, err)
			}

			res <- &message.SyncInsert{Record: record}

			if !resp.GraphSearch.PageInfo.HasNextPage {
				break
			}
			after = resp.GraphSearch.PageInfo.EndCursor
		}

		return nil
	}
}

func buildInventoryRecord(table *schema.Table, nodes []wiz.GraphSearchNode) (arrow.Record, error) {
	bldr := array.NewRecordBuilder(memory.DefaultAllocator, table.ToArrowSchema())
	defer bldr.Release()

	for _, node := range nodes {
		for _, entity := range node.Entities {
			props := make(map[string]any)
			if entity.Properties != nil {
				_ = json.Unmarshal(entity.Properties, &props)
			}

			for i, col := range table.Columns {
				switch col.Name {
				case "id":
					bldr.Field(i).(*array.StringBuilder).Append(entity.ID)
				case "name":
					bldr.Field(i).(*array.StringBuilder).Append(entity.Name)
				case "raw_json":
					rawJSON, _ := json.Marshal(entity)
					appendJSON(bldr.Field(i), rawJSON)
				default:
					val := getStringProp(props, col.Name)
					bldr.Field(i).(*array.StringBuilder).Append(val)
				}
			}
		}
	}

	return bldr.NewRecord(), nil
}

func getStringProp(props map[string]any, key string) string {
	if v, ok := props[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	camelKey := snakeToCamel(key)
	if v, ok := props[camelKey]; ok {
		if s, ok := v.(string); ok {
			return s
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	return ""
}

func snakeToCamel(s string) string {
	result := make([]byte, 0, len(s))
	upper := false
	for i := 0; i < len(s); i++ {
		if s[i] == '_' {
			upper = true
			continue
		}
		if upper && s[i] >= 'a' && s[i] <= 'z' {
			result = append(result, s[i]-32)
			upper = false
		} else {
			result = append(result, s[i])
		}
	}
	return string(result)
}
