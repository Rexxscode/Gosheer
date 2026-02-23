package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260223024805CreateCategoriesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260223024805CreateCategoriesTable) Signature() string {
	return "20260223024805_create_categories_table"
}

// Up Run the migrations.
func (r *M20260223024805CreateCategoriesTable) Up() error {
	if !facades.Schema().HasTable("categories") {
		return facades.Schema().Create("categories", func(table schema.Blueprint) {
			table.ID()
			table.String("name", 100)
			table.Text("description").Nullable()
			table.TimestampsTz()
			table.Unique("name")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260223024805CreateCategoriesTable) Down() error {
	return facades.Schema().DropIfExists("categories")
}
