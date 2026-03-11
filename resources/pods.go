package resources

import (
	"github.com/apache/arrow-go/v18/arrow"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	cqtypes "github.com/cloudquery/plugin-sdk/v4/types"
)

func init() {
	registerResolver("wiz_pods", resolveInventory("POD"))
}

func Pods() *schema.Table {
	return &schema.Table{
		Name: "wiz_pods",
		Columns: schema.ColumnList{
			schema.Column{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true, PrimaryKeyComponent: true},
			schema.Column{Name: "external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "name", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "namespace", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "node_name", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "cluster_external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "image_external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "status", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "raw_json", Type: cqtypes.ExtensionTypes.JSON},
		},
	}
}
