package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260223024808CreateProductsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260223024808CreateProductsTable) Signature() string {
	return "20260223024808_create_products_table"
}

// Up Run the migrations.
func (r *M20260223024808CreateProductsTable) Up() error {
	if !facades.Schema().HasTable("products") {
		return facades.Schema().Create("products", func(table schema.Blueprint) {
			table.ID()
			table.String("name", 120)
			table.ForeignID("category_id").Constrained("categories", "id", "products_category_id_foreign").RestrictOnDelete().CascadeOnUpdate()
			table.UnsignedBigInteger("price").Default(0)
			table.UnsignedInteger("stock").Default(0)
			table.Text("description").Nullable()
			table.TimestampsTz()
			table.Index("category_id")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260223024808CreateProductsTable) Down() error {
	return facades.Schema().DropIfExists("products")
}
