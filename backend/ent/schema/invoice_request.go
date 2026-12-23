package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// InvoiceRequest records a user's manual invoice request.
type InvoiceRequest struct { ent.Schema }

func (InvoiceRequest) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "invoice_requests"}}
}

func (InvoiceRequest) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id"),
		field.Int64("payment_order_id").Optional().Nillable(),
		field.String("status").MaxLen(20).Default("PENDING"),
		field.Float("total_amount").SchemaType(map[string]string{dialect.Postgres: "decimal(20,2)"}),
		field.Float("fee_rate").SchemaType(map[string]string{dialect.Postgres: "decimal(10,4)"}),
		field.Float("fee_amount").SchemaType(map[string]string{dialect.Postgres: "decimal(20,2)"}),
		field.String("invoice_company").MaxLen(255),
		field.String("invoice_item").MaxLen(100).Default("生产生活服务"),
		field.String("title").MaxLen(255),
		field.String("tax_number").MaxLen(100),
		field.String("email").MaxLen(255),
		field.String("phone").MaxLen(50).Optional().Nillable(),
		field.String("admin_note").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "text"}),
		field.String("file_path").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "text"}),
		field.String("file_name").Optional().Nillable().MaxLen(255),
		field.Int64("file_size").Optional().Nillable(),
		field.Time("uploaded_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("delivered_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Int64("delivered_by").Optional().Nillable(),
		field.Time("created_at").Default(time.Now).Immutable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}
