package app

import (
	"ztock/internal/domain"
	"ztock/internal/service"
)

// API is the small, typed boundary exposed to the React frontend by Wails.
type API struct{ service *service.Service }

func New(s *service.Service) *API                       { return &API{service: s} }
func (a *API) Products() ([]domain.Product, error)      { return a.service.Products() }
func (a *API) SaveProduct(p domain.Product) error       { return a.service.SaveProduct(p) }
func (a *API) DeleteProduct(id uint) error              { return a.service.DeleteProduct(id) }
func (a *API) Weeks() ([]domain.Week, error)            { return a.service.Weeks() }
func (a *API) SaveWeek(w domain.Week) error             { return a.service.SaveWeek(w) }
func (a *API) DeleteWeek(id uint) error                 { return a.service.DeleteWeek(id) }
func (a *API) SaveNeed(n domain.Need) error             { return a.service.SaveNeed(n) }
func (a *API) Needs(company int) ([]domain.Need, error) { return a.service.Needs(company) }
func (a *API) DeleteNeed(productID uint, company int, weekID uint) error {
	return a.service.DeleteNeed(productID, company, weekID)
}
func (a *API) SaveMovement(m domain.Movement) error       { return a.service.SaveMovement(m) }
func (a *API) Plan(company int) ([]domain.PlanRow, error) { return a.service.Plan(company) }
func (a *API) Settings() ([]domain.Setting, error)        { return a.service.Settings() }
func (a *API) SaveSetting(key, value string) error        { return a.service.SaveSetting(key, value) }
func (a *API) ExportProducts() ([]byte, error)            { return a.service.ExportProducts() }
func (a *API) ExportNeeds(company int) ([]byte, error)    { return a.service.ExportNeeds(company) }
func (a *API) ExportPlan(company int) ([]byte, error)     { return a.service.ExportPlan(company) }
func (a *API) CreateBackup() ([]byte, error)              { return a.service.CreateBackup() }
func (a *API) RestoreBackup(data string) error            { return a.service.RestoreBackup(data) }
