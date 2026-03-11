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
	registerResolver("wiz_vulnerabilities", resolveVulnerabilities)
}

func Vulnerabilities() *schema.Table {
	return &schema.Table{
		Name: "wiz_vulnerabilities",
		Columns: schema.ColumnList{
			schema.Column{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true, PrimaryKeyComponent: true},
			schema.Column{Name: "external_id", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "name", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "description", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "published_at", Type: arrow.FixedWidthTypes.Timestamp_us},
			schema.Column{Name: "severity", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "has_cisa_kev_exploit", Type: arrow.FixedWidthTypes.Boolean},
			schema.Column{Name: "source_url", Type: arrow.BinaryTypes.String},
			schema.Column{Name: "source_feeds_json", Type: cqtypes.ExtensionTypes.JSON},
			schema.Column{Name: "raw_json", Type: cqtypes.ExtensionTypes.JSON},
		},
	}
}

func resolveVulnerabilities(ctx context.Context, q Querier, table *schema.Table, res chan<- message.SyncMessage) error {
	var after string
	pageSize := q.PageSize()

	// Build filter with project scoping
	filterBy := map[string]any{}
	if pids := q.ProjectIDs(); len(pids) > 0 {
		filterBy["projectId"] = pids
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		variables := map[string]any{
			"first": pageSize,
		}
		if len(filterBy) > 0 {
			variables["filterBy"] = filterBy
		}
		if after != "" {
			variables["after"] = after
		}

		data, err := q.Query(ctx, wiz.VulnerabilitiesQuery, variables)
		if err != nil {
			return fmt.Errorf("querying vulnerabilities: %w", err)
		}

		var resp wiz.VulnerabilitiesResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("parsing vulnerabilities response: %w", err)
		}

		if len(resp.Vulnerabilities.Nodes) == 0 {
			break
		}

		record, err := buildVulnerabilitiesRecord(table, resp.Vulnerabilities.Nodes)
		if err != nil {
			return fmt.Errorf("building record: %w", err)
		}

		res <- &message.SyncInsert{Record: record}

		if !resp.Vulnerabilities.PageInfo.HasNextPage {
			break
		}
		after = resp.Vulnerabilities.PageInfo.EndCursor
	}

	return nil
}

func buildVulnerabilitiesRecord(table *schema.Table, vulns []wiz.Vulnerability) (arrow.Record, error) {
	bldr := array.NewRecordBuilder(memory.DefaultAllocator, table.ToArrowSchema())
	defer bldr.Release()

	for _, v := range vulns {
		i := 0
		bldr.Field(i).(*array.StringBuilder).Append(v.ID)
		i++
		bldr.Field(i).(*array.StringBuilder).Append(v.ExternalID)
		i++
		bldr.Field(i).(*array.StringBuilder).Append(v.Name)
		i++
		bldr.Field(i).(*array.StringBuilder).Append(v.Description)
		i++
		appendTimestamp(bldr.Field(i).(*array.TimestampBuilder), v.PublishedAt)
		i++
		bldr.Field(i).(*array.StringBuilder).Append(v.Severity)
		i++
		bldr.Field(i).(*array.BooleanBuilder).Append(v.HasCisaKevExploit)
		i++
		bldr.Field(i).(*array.StringBuilder).Append(v.SourceURL)
		i++

		feedsJSON, _ := json.Marshal(v.SourceFeeds)
		appendJSON(bldr.Field(i), feedsJSON)
		i++

		rawJSON, _ := json.Marshal(v)
		appendJSON(bldr.Field(i), rawJSON)
	}

	return bldr.NewRecord(), nil
}
