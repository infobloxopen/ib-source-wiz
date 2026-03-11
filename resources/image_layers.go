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
	registerResolver("wiz_image_layers", resolveImageLayers)
}

func ImageLayers() *schema.Table {
	return &schema.Table{
		Name: "wiz_image_layers",
		Columns: schema.ColumnList{
			schema.Column{Name: "image_id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true, PrimaryKeyComponent: true},
			schema.Column{Name: "image_name", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "image_digest", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "layer_digest", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true, PrimaryKeyComponent: true},
			schema.Column{Name: "media_type", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "size_bytes", Type: arrow.PrimitiveTypes.Int64},
			schema.Column{Name: "order_index", Type: arrow.PrimitiveTypes.Int32, PrimaryKeyComponent: true},
			schema.Column{Name: "command", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "source", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "raw_json", Type: cqtypes.ExtensionTypes.JSON},
		},
	}
}

// resolveImageLayers fetches container images and extracts layer information
// from the properties. Layers found in Wiz's graph data (e.g. from image scan
// results stored in properties) are extracted and emitted as rows.
func resolveImageLayers(ctx context.Context, q Querier, table *schema.Table, res chan<- message.SyncMessage) error {
	var after string
	pageSize := q.PageSize()

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		queryInput := map[string]any{
			"type": []string{"CONTAINER_IMAGE"},
		}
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

		data, err := q.Query(ctx, wiz.ContainerImageLayersQuery, variables)
		if err != nil {
			return fmt.Errorf("querying container images for layers: %w", err)
		}

		var resp wiz.GraphSearchResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("parsing container images response: %w", err)
		}

		if len(resp.GraphSearch.Nodes) == 0 {
			break
		}

		record, err := buildImageLayersRecord(table, resp.GraphSearch.Nodes)
		if err != nil {
			return fmt.Errorf("building image layers record: %w", err)
		}

		if record.NumRows() > 0 {
			res <- &message.SyncInsert{Record: record}
		}

		if !resp.GraphSearch.PageInfo.HasNextPage {
			break
		}
		after = resp.GraphSearch.PageInfo.EndCursor
	}

	return nil
}

func buildImageLayersRecord(table *schema.Table, nodes []wiz.GraphSearchNode) (arrow.Record, error) {
	bldr := array.NewRecordBuilder(memory.DefaultAllocator, table.ToArrowSchema())
	defer bldr.Release()

	for _, node := range nodes {
		for _, entity := range node.Entities {
			props := make(map[string]any)
			if entity.Properties != nil {
				_ = json.Unmarshal(entity.Properties, &props)
			}

			imageDigest, _ := props["digest"].(string)
			if imageDigest == "" {
				imageDigest, _ = props["imageDigest"].(string)
			}

			// Extract layers from properties
			layers := extractLayers(props)
			if len(layers) == 0 {
				continue
			}

			for idx, layer := range layers {
				bldr.Field(0).(*array.StringBuilder).Append(entity.ID)       // image_id
				bldr.Field(1).(*array.StringBuilder).Append(entity.Name)     // image_name
				bldr.Field(2).(*array.StringBuilder).Append(imageDigest)     // image_digest
				bldr.Field(3).(*array.StringBuilder).Append(layer.Digest)    // layer_digest
				bldr.Field(4).(*array.StringBuilder).Append(layer.MediaType) // media_type

				if layer.Size > 0 {
					bldr.Field(5).(*array.Int64Builder).Append(layer.Size)
				} else {
					bldr.Field(5).(*array.Int64Builder).AppendNull()
				}

				bldr.Field(6).(*array.Int32Builder).Append(int32(idx))     // order_index
				bldr.Field(7).(*array.StringBuilder).Append(layer.Command) // command
				bldr.Field(8).(*array.StringBuilder).Append("wiz_graph")   // source

				rawJSON, _ := json.Marshal(layer)
				appendJSON(bldr.Field(9), rawJSON) // raw_json
			}
		}
	}

	return bldr.NewRecord(), nil
}

type imageLayer struct {
	Digest    string `json:"digest"`
	MediaType string `json:"mediaType"`
	Size      int64  `json:"size"`
	Command   string `json:"command"`
}

// extractLayers tries multiple property paths to find layer data from Wiz graph entities.
func extractLayers(props map[string]any) []imageLayer {
	// Try "layers" property directly
	if layersRaw, ok := props["layers"]; ok {
		return parseLayers(layersRaw)
	}

	// Try "imageConfig.layers"
	if cfg, ok := props["imageConfig"].(map[string]any); ok {
		if layersRaw, ok := cfg["layers"]; ok {
			return parseLayers(layersRaw)
		}
	}

	// Try "scanResults.layers"
	if scan, ok := props["scanResults"].(map[string]any); ok {
		if layersRaw, ok := scan["layers"]; ok {
			return parseLayers(layersRaw)
		}
	}

	return nil
}

func parseLayers(raw any) []imageLayer {
	data, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var layers []imageLayer
	if err := json.Unmarshal(data, &layers); err != nil {
		return nil
	}
	return layers
}
