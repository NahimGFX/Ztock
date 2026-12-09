package repository

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"os"
	"path/filepath"
	"ztock/internal/domain"
)

func Open(path string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	db, err := gorm.Open(sqlite.Open(path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err = db.AutoMigrate(&domain.Product{}, &domain.Week{}, &domain.Need{}, &domain.Movement{}, &domain.Setting{}); err != nil {
		return nil, err
	}
	var legacyInitialColumn int64
	if err = db.Raw("SELECT COUNT(*) FROM pragma_table_info('products') WHERE name = ?", "initial").Scan(&legacyInitialColumn).Error; err != nil {
		return nil, err
	}
	if legacyInitialColumn > 0 {
		if err = db.Exec("UPDATE products SET initial1 = initial WHERE initial1 = 0 AND initial2 = 0 AND initial3 = 0 AND initial <> 0").Error; err != nil {
			return nil, err
		}
	}
	var count int64
	if err = db.Model(&domain.Week{}).Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		for i := 1; i <= 3; i++ {
			if err = db.Create(&domain.Week{Name: "Semana " + itoa(i), Order: i}).Error; err != nil {
				return nil, err
			}
		}
	}
	for i := 1; i <= 3; i++ {
		key := "company_" + itoa(i)
		db.FirstOrCreate(&domain.Setting{Key: key, Value: "Empresa " + itoa(i)}, domain.Setting{Key: key})
	}
	return db, nil
}
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	b := []byte{}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
