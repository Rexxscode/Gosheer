package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260223024801CreateUsersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260223024801CreateUsersTable) Signature() string {
	return "20260223024801_create_users_table"
}

// Up Run the migrations.
func (r *M20260223024801CreateUsersTable) Up() error {
	if !facades.Schema().HasTable("users") {
		return facades.Schema().Create("users", func(table schema.Blueprint) {
			table.ID()
			table.String("name", 100)
			table.String("email", 150)
			table.String("password")
			table.TimestampsTz()
			table.Unique("email")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260223024801CreateUsersTable) Down() error {
	return facades.Schema().DropIfExists("users")
}
