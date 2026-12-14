package product

import (
	"log/slog"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The demo catalog: 3 categories and 12 products, two out of stock, one
// switched off, and two at the same price (to see how a cursor breaks the
// tie by id).
var demoCategories = [][2]string{{"mobile-phones", "Mobile Phones"}, {"toys", "Toys"}, {"books", "Books"}}

var demoProducts = []struct {
	category    string
	name        string
	description string
	price       int64 // paisa
	stock       int
	active      bool
}{
	{"mobile-phones", "Walton Primo R10", "6.6 inch, 128 GB", 1299900, 25, true},
	{"mobile-phones", "Symphony Z60", "6.5 inch, 64 GB", 999900, 40, true},
	{"mobile-phones", "Samsung Galaxy A15", "6.5 inch, 128 GB", 2199900, 12, true},
	{"mobile-phones", "Xiaomi Redmi 13C", "6.7 inch, 128 GB", 1549900, 0, true},
	{"mobile-phones", "Nokia 105", "Button phone, long battery", 199900, 60, true},
	{"toys", "Remote Control Car", "Rechargeable, 2.4 GHz", 249900, 15, true},
	{"toys", "Lego Classic Box", "484 pieces", 249900, 8, true},
	{"toys", "Rubik's Cube 3x3", "Speed cube", 49900, 30, true},
	{"toys", "Teddy Bear", "40 cm", 89900, 0, true},
	{"books", "The Go Programming Language", "Donovan and Kernighan", 450000, 5, true},
	{"books", "Database Internals", "Alex Petrov", 520000, 3, true},
	{"books", "Clean Code", "Robert C. Martin", 380000, 7, false},
}

// DemoSeeder adds the demo catalog. Like the demo accounts it is for
// development only (-seed-demo), and a second run adds nothing.
func DemoSeeder(tx *gorm.DB) error {
	ids := map[string]int64{}
	for _, c := range demoCategories {
		err := tx.Exec("INSERT INTO categories (slug, name) VALUES (?, ?) ON CONFLICT (slug) DO NOTHING", c[0], c[1]).Error
		if err != nil {
			return err
		}
		var id int64
		if err := tx.Raw("SELECT id FROM categories WHERE slug = ?", c[0]).Scan(&id).Error; err != nil {
			return err
		}
		ids[c[0]] = id
	}
	added := 0
	for _, d := range demoProducts {
		p := Product{CategoryID: ids[d.category], Name: d.name, Slug: Slugify(d.name), Description: d.description,
			PricePaisa: d.price, Stock: d.stock, IsActive: d.active}
		// The slug is already there (second run): do nothing.
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&p)
		if res.Error != nil {
			return res.Error
		}
		added += int(res.RowsAffected)
	}
	if added > 0 {
		slog.Info("demo catalog added", "categories", len(demoCategories), "products", added)
	}
	return nil
}
