package service

import (
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strings"
	"ztock/internal/domain"
)

type Service struct {
	db     *gorm.DB
	dbPath string
}

func New(db *gorm.DB, dbPath string) *Service { return &Service{db: db, dbPath: dbPath} }
func (s *Service) Needs(company int) ([]domain.Need, error) {
	if company < 0 || company > 3 {
		return nil, errors.New("Elige una empresa.")
	}
	var v []domain.Need
	if company != 0 {
		e := s.db.Where("company = ?", company).Find(&v).Error
		return v, e
	}
	type total struct {
		ProductID uint
		WeekID    uint
		Quantity  float64
	}
	var totals []total
	err := s.db.Model(&domain.Need{}).Select("product_id, week_id, SUM(quantity) AS quantity").Group("product_id, week_id").Scan(&totals).Error
	for _, t := range totals {
		v = append(v, domain.Need{ProductID: t.ProductID, WeekID: t.WeekID, Quantity: t.Quantity})
	}
	return v, err
}
func (s *Service) DeleteNeed(productID uint, company int, weekID uint) error {
	return s.db.Where("product_id = ? AND company = ? AND week_id = ?", productID, company, weekID).Delete(&domain.Need{}).Error
}
func (s *Service) Products() ([]domain.Product, error) {
	var v []domain.Product
	e := s.db.Order("name COLLATE NOCASE").Find(&v).Error
	return v, e
}
func (s *Service) SaveProduct(p domain.Product) error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return errors.New("Escribe el nombre del producto.")
	}
	if p.Initial1 < 0 || p.Initial2 < 0 || p.Initial3 < 0 {
		return errors.New("El inventario inicial no puede ser negativo.")
	}
	if p.ID == 0 {
		return s.db.Create(&p).Error
	}
	return s.db.Model(&domain.Product{}).Where("id = ?", p.ID).Updates(map[string]any{"name": p.Name, "code1": p.Code1, "code2": p.Code2, "code3": p.Code3, "initial1": p.Initial1, "initial2": p.Initial2, "initial3": p.Initial3}).Error
}
func (s *Service) DeleteProduct(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if e := tx.Where("product_id = ?", id).Delete(&domain.Need{}).Error; e != nil {
			return e
		}
		if e := tx.Where("product_id = ?", id).Delete(&domain.Movement{}).Error; e != nil {
			return e
		}
		return tx.Delete(&domain.Product{}, id).Error
	})
}
func (s *Service) Weeks() ([]domain.Week, error) {
	var v []domain.Week
	e := s.db.Order("`order`").Find(&v).Error
	return v, e
}
func (s *Service) SaveWeek(w domain.Week) error {
	w.Name = strings.TrimSpace(w.Name)
	if w.Name == "" {
		return errors.New("Escribe el nombre de la semana.")
	}
	if w.Order < 1 {
		return errors.New("El orden debe ser mayor que cero.")
	}
	var duplicate int64
	if err := s.db.Model(&domain.Week{}).Where("`order` = ? AND id <> ?", w.Order, w.ID).Count(&duplicate).Error; err != nil {
		return err
	}
	if duplicate > 0 {
		return errors.New("Ya existe una semana con ese orden. Elige otro número.")
	}
	if w.ID == 0 {
		return s.db.Create(&w).Error
	}
	return s.db.Model(&w).Updates(map[string]any{"name": w.Name, "order": w.Order}).Error
}
func (s *Service) DeleteWeek(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if e := tx.Where("week_id = ?", id).Delete(&domain.Need{}).Error; e != nil {
			return e
		}
		if e := tx.Where("week_id = ?", id).Delete(&domain.Movement{}).Error; e != nil {
			return e
		}
		return tx.Delete(&domain.Week{}, id).Error
	})
}
func (s *Service) SaveNeed(n domain.Need) error {
	if n.Company < 1 || n.Company > 3 {
		return errors.New("Elige una empresa.")
	}
	if n.Quantity < 0 {
		return errors.New("La cantidad no puede ser negativa.")
	}
	var productCount int64
	if err := s.db.Model(&domain.Product{}).Where("id = ?", n.ProductID).Count(&productCount).Error; err != nil {
		return err
	}
	if productCount == 0 {
		return errors.New("El producto elegido ya no está disponible.")
	}
	var weekCount int64
	if err := s.db.Model(&domain.Week{}).Where("id = ?", n.WeekID).Count(&weekCount).Error; err != nil {
		return err
	}
	if weekCount == 0 {
		return errors.New("La semana elegida ya no está disponible.")
	}
	return s.db.Where(domain.Need{ProductID: n.ProductID, Company: n.Company, WeekID: n.WeekID}).Assign(domain.Need{Quantity: n.Quantity}).FirstOrCreate(&n).Error
}
func (s *Service) SaveMovement(m domain.Movement) error {
	if m.Company < 1 || m.Company > 3 {
		return errors.New("Elige una empresa.")
	}
	if m.Order < 0 || m.InTransit < 0 {
		return errors.New("Los valores no pueden ser negativos.")
	}
	var productCount int64
	if err := s.db.Model(&domain.Product{}).Where("id = ?", m.ProductID).Count(&productCount).Error; err != nil {
		return err
	}
	if productCount == 0 {
		return errors.New("El producto elegido ya no está disponible.")
	}
	var weekCount int64
	if err := s.db.Model(&domain.Week{}).Where("id = ?", m.WeekID).Count(&weekCount).Error; err != nil {
		return err
	}
	if weekCount == 0 {
		return errors.New("La semana elegida ya no está disponible.")
	}
	return s.db.Where(domain.Movement{ProductID: m.ProductID, Company: m.Company, WeekID: m.WeekID}).Assign(domain.Movement{Order: m.Order, InTransit: m.InTransit}).FirstOrCreate(&m).Error
}
func (s *Service) Plan(company int) ([]domain.PlanRow, error) {
	if company < 0 || company > 3 {
		return nil, fmt.Errorf("empresa inválida")
	}
	var ps []domain.Product
	var ws []domain.Week
	if e := s.db.Order("name COLLATE NOCASE").Find(&ps).Error; e != nil {
		return nil, e
	}
	if e := s.db.Order("`order`").Find(&ws).Error; e != nil {
		return nil, e
	}
	var needs []domain.Need
	var moves []domain.Movement
	needQuery := s.db
	moveQuery := s.db
	if company != 0 {
		needQuery = needQuery.Where("company = ?", company)
		moveQuery = moveQuery.Where("company = ?", company)
	}
	if e := needQuery.Find(&needs).Error; e != nil {
		return nil, e
	}
	if e := moveQuery.Find(&moves).Error; e != nil {
		return nil, e
	}
	nm := map[string]float64{}
	mm := map[string]domain.Movement{}
	for _, n := range needs {
		nm[key(n.ProductID, n.WeekID)] += n.Quantity
	}
	for _, m := range moves {
		k := key(m.ProductID, m.WeekID)
		combined := mm[k]
		combined.Order += m.Order
		combined.InTransit += m.InTransit
		mm[k] = combined
	}
	out := make([]domain.PlanRow, 0, len(ps))
	for _, p := range ps {
		balance := p.Initial1 + p.Initial2 + p.Initial3
		if company != 0 {
			balance = p.InitialForCompany(company)
		}
		row := domain.PlanRow{Product: p}
		for _, w := range ws {
			k := key(p.ID, w.ID)
			m := mm[k]
			balance = balance - nm[k] + m.Order + m.InTransit
			row.Weeks = append(row.Weeks, domain.PlanWeek{Week: w, Need: nm[k], Order: m.Order, InTransit: m.InTransit, Balance: balance})
		}
		out = append(out, row)
	}
	return out, nil
}
func key(p, w uint) string { return fmt.Sprintf("%d:%d", p, w) }
func (s *Service) Settings() ([]domain.Setting, error) {
	var v []domain.Setting
	e := s.db.Order("key").Find(&v).Error
	return v, e
}
func (s *Service) SaveSetting(k, v string) error {
	if k != "company_1" && k != "company_2" && k != "company_3" {
		return errors.New("Configuración desconocida.")
	}
	if strings.TrimSpace(v) == "" {
		return errors.New("El nombre de empresa no puede quedar vacío.")
	}
	return s.db.Save(&domain.Setting{Key: k, Value: strings.TrimSpace(v)}).Error
}
