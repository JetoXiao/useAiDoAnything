package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// InvoiceRequestOrder links an invoice request to a paid order. An order can
// appear in at most one request, which enforces the no-double-invoicing rule.
type InvoiceRequestOrder struct { ent.Schema }

func (InvoiceRequestOrder) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "invoice_request_orders"}}
}

func (InvoiceRequestOrder) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("invoice_request_id"),
		field.Int64("payment_order_id"),
		field.Time("created_at").Default(time.Now).Immutable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (InvoiceRequestOrder) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("payment_order_id").Unique(),
		index.Fields("invoice_request_id", "payment_order_id").Unique(),
	}
}
