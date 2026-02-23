package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"
	"goravel/database/migrations"
)

func Migrations() []schema.Migration {
	return []schema.Migration{
		&migrations.M20210101000001CreateJobsTable{},
		&migrations.M20260223024801CreateUsersTable{},
		&migrations.M20260223024805CreateCategoriesTable{},
		&migrations.M20260223024808CreateProductsTable{},
		&migrations.M20260223024811CreateTransactionsTable{},
		&migrations.M20260223024813CreateTransactionItemsTable{},
	}
}
