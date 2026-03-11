package resources

import (
	"time"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
)

func appendFloat64(b *array.Float64Builder, v *float64) {
	if v == nil {
		b.AppendNull()
	} else {
		b.Append(*v)
	}
}

func appendTimestamp(b *array.TimestampBuilder, v *time.Time) {
	if v == nil {
		b.AppendNull()
	} else {
		b.Append(arrow.Timestamp(v.UnixMicro()))
	}
}

func appendJSON(b array.Builder, data []byte) {
	if data == nil {
		b.AppendNull()
	} else {
		// The JSON extension type builder accepts raw bytes
		if sb, ok := b.(*array.StringBuilder); ok {
			sb.Append(string(data))
		} else {
			b.AppendNull()
		}
	}
}
