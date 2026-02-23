package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260223024813CreateTransactionItemsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260223024813CreateTransactionItemsTable) Signature() string {
	return "20260223024813_create_transaction_items_table"
}

// Up Run the migrations.
func (r *M20260223024813CreateTransactionItemsTable) Up() error {
	if !facades.Schema().HasTable("transaction_items") {
		return facades.Schema().Create("transaction_items", func(table schema.Blueprint) {
			table.ID()
			table.ForeignID("transaction_id").Constrained("transactions", "id", "transaction_items_transaction_id_foreign").CascadeOnDelete().CascadeOnUpdate()
			table.ForeignID("product_id").Constrained("products", "id", "transaction_items_product_id_foreign").RestrictOnDelete().CascadeOnUpdate()
			table.UnsignedInteger("quantity").Default(1)
			table.UnsignedBigInteger("price").Default(0)
			table.UnsignedBigInteger("subtotal").Default(0)
			table.TimestampsTz()
			table.Index("transaction_id")
			table.Index("product_id")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260223024813CreateTransactionItemsTable) Down() error {
	return facades.Schema().DropIfExists("transaction_items")
}
