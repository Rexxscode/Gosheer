package seeders

import (
	"goravel/app/facades"
	"goravel/app/models"
)

type DatabaseSeeder struct {
}

// Signature The name and signature of the seeder.
func (s *DatabaseSeeder) Signature() string {
	return "DatabaseSeeder"
}

// Run executes the seeder logic.
func (s *DatabaseSeeder) Run() error {
	userCount, err := facades.Orm().Query().Model(&models.User{}).Count()
	if err != nil {
		return err
	}

	if userCount == 0 {
		password, err := facades.Hash().Make("password")
		if err != nil {
			return err
		}

		admin := models.User{
			Name:     "Admin Gosheer",
			Email:    "admin@gosheer.test",
			Password: password,
		}
		if err := facades.Orm().Query().Create(&admin); err != nil {
			return err
		}
	}

	categoryCount, err := facades.Orm().Query().Model(&models.Category{}).Count()
	if err != nil {
		return err
	}

	categories := []models.Category{
		{Name: "Makanan", Description: "Produk makanan siap jual"},
		{Name: "Minuman", Description: "Produk minuman dingin dan panas"},
		{Name: "Sembako", Description: "Kebutuhan pokok harian"},
		{Name: "Snack", Description: "Camilan ringan"},
	}

	if categoryCount == 0 {
		for i := range categories {
			if err := facades.Orm().Query().Create(&categories[i]); err != nil {
				return err
			}
		}
	} else {
		if err := facades.Orm().Query().Get(&categories); err != nil {
			return err
		}
	}

	productCount, err := facades.Orm().Query().Model(&models.Product{}).Count()
	if err != nil {
		return err
	}
	if productCount > 0 {
		return nil
	}

	if len(categories) < 4 {
		return nil
	}

	products := []models.Product{
		{Name: "Nasi Kotak Ayam", CategoryID: categories[0].ID, Price: 22000, Stock: 40, Description: "Nasi kotak dengan ayam goreng dan lalapan"},
		{Name: "Mie Goreng Spesial", CategoryID: categories[0].ID, Price: 18000, Stock: 35, Description: "Mie goreng dengan topping telur dan ayam"},
		{Name: "Es Teh Manis", CategoryID: categories[1].ID, Price: 5000, Stock: 120, Description: "Es teh manis segar"},
		{Name: "Kopi Susu Gula Aren", CategoryID: categories[1].ID, Price: 15000, Stock: 60, Description: "Kopi susu dengan gula aren"},
		{Name: "Beras Premium 5kg", CategoryID: categories[2].ID, Price: 76000, Stock: 25, Description: "Beras premium kualitas super"},
		{Name: "Minyak Goreng 1L", CategoryID: categories[2].ID, Price: 21000, Stock: 70, Description: "Minyak goreng kemasan 1 liter"},
		{Name: "Gula Pasir 1kg", CategoryID: categories[2].ID, Price: 18000, Stock: 55, Description: "Gula pasir putih bersih"},
		{Name: "Keripik Singkong Balado", CategoryID: categories[3].ID, Price: 12000, Stock: 80, Description: "Keripik singkong rasa balado"},
		{Name: "Kacang Panggang", CategoryID: categories[3].ID, Price: 10000, Stock: 90, Description: "Kacang panggang gurih"},
		{Name: "Biskuit Cokelat", CategoryID: categories[3].ID, Price: 8500, Stock: 100, Description: "Biskuit cokelat renyah"},
	}

	for i := range products {
		if err := facades.Orm().Query().Create(&products[i]); err != nil {
			return err
		}
	}

	return nil
}
