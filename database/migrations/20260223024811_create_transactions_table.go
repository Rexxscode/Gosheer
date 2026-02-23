package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260223024811CreateTransactionsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260223024811CreateTransactionsTable) Signature() string {
	return "20260223024811_create_transactions_table"
}

// Up Run the migrations.
func (r *M20260223024811CreateTransactionsTable) Up() error {
	if !facades.Schema().HasTable("transactions") {
		return facades.Schema().Create("transactions", func(table schema.Blueprint) {
			table.ID()
			table.ForeignID("user_id").Constrained("users", "id", "transactions_user_id_foreign").RestrictOnDelete().CascadeOnUpdate()
			table.String("invoice_number", 50)
			table.UnsignedBigInteger("total_amount").Default(0)
			table.UnsignedBigInteger("paid_amount").Default(0)
			table.UnsignedBigInteger("change_amount").Default(0)
			table.Date("transaction_date")
			table.TimestampsTz()
			table.Unique("invoice_number")
			table.Index("user_id")
			table.Index("transaction_date")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260223024811CreateTransactionsTable) Down() error {
	return facades.Schema().DropIfExists("transactions")
}
