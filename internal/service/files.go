package service

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
	"ztock/internal/repository"
)

func workbook(path, sheet string, headers []string) (*excelize.File, error) {
	f := excelize.NewFile()
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return nil, err
	}
	for i, h := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetCellValue(sheet, col+"1", h); err != nil {
			return nil, err
		}
	}
	style, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Color: []string{"1769AA"}, Pattern: 1}})
	if err == nil {
		last, _ := excelize.ColumnNumberToName(len(headers))
		_ = f.SetCellStyle(sheet, "A1", last+"1", style)
	}
	f.SetActiveSheet(0)
	return f, nil
}
func saveWorkbook(f *excelize.File) ([]byte, error) {
	defer f.Close()
	b, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
func (s *Service) ExportProducts() ([]byte, error) {
	rows, e := s.Products()
	if e != nil {
		return nil, e
	}
	f, e := workbook("", "Productos", []string{"Producto", "Código Empresa 1", "Código Empresa 2", "Código Empresa 3", "Inventario inicial Empresa 1", "Inventario inicial Empresa 2", "Inventario inicial Empresa 3"})
	if e != nil {
		return nil, e
	}
	for i, p := range rows {
		r := i + 2
		for c, v := range []any{p.Name, p.Code1, p.Code2, p.Code3, p.Initial1, p.Initial2, p.Initial3} {
			col, _ := excelize.ColumnNumberToName(c + 1)
			if e = f.SetCellValue("Productos", fmt.Sprintf("%s%d", col, r), v); e != nil {
				return nil, e
			}
		}
	}
	return saveWorkbook(f)
}
func (s *Service) ExportNeeds(company int) ([]byte, error) {
	needs, e := s.Needs(company)
	if e != nil {
		return nil, e
	}
	products, e := s.Products()
	if e != nil {
		return nil, e
	}
	weeks, e := s.Weeks()
	if e != nil {
		return nil, e
	}
	pm := map[uint]string{}
	wm := map[uint]string{}
	for _, p := range products {
		pm[p.ID] = p.Name
	}
	for _, w := range weeks {
		wm[w.ID] = w.Name
	}
	f, e := workbook("", "Necesidades", []string{"Producto", "Empresa", "Semana", "Cantidad"})
	if e != nil {
		return nil, e
	}
	companyName := any(company)
	if company == 0 {
		companyName = "Todas"
	}
	for i, n := range needs {
		for c, v := range []any{pm[n.ProductID], companyName, wm[n.WeekID], n.Quantity} {
			col, _ := excelize.ColumnNumberToName(c + 1)
			_ = f.SetCellValue("Necesidades", fmt.Sprintf("%s%d", col, i+2), v)
		}
	}
	return saveWorkbook(f)
}
func (s *Service) ExportPlan(company int) ([]byte, error) {
	rows, e := s.Plan(company)
	if e != nil {
		return nil, e
	}
	weeks, e := s.Weeks()
	if e != nil {
		return nil, e
	}
	heads := []string{"Producto", "Inventario inicial"}
	for _, w := range weeks {
		heads = append(heads, w.Name+" necesidad", w.Name+" pedido", w.Name+" en tránsito", w.Name+" saldo final")
	}
	f, e := workbook("", "Planificador", heads)
	if e != nil {
		return nil, e
	}
	for i, row := range rows {
		initial := row.Product.InitialForCompany(company)
		if company == 0 {
			initial = row.Product.Initial1 + row.Product.Initial2 + row.Product.Initial3
		}
		vals := []any{row.Product.Name, initial}
		for _, w := range row.Weeks {
			vals = append(vals, w.Need, w.Order, w.InTransit, w.Balance)
		}
		for c, v := range vals {
			col, _ := excelize.ColumnNumberToName(c + 1)
			_ = f.SetCellValue("Planificador", fmt.Sprintf("%s%d", col, i+2), v)
		}
	}
	return saveWorkbook(f)
}
func (s *Service) CreateBackup() ([]byte, error) {
	file, err := os.CreateTemp("", "ztock-respaldo-*.db")
	if err != nil {
		return nil, err
	}
	path := file.Name()
	_ = file.Close()
	_ = os.Remove(path)
	defer os.Remove(path)
	quoted := strings.ReplaceAll(filepath.Clean(path), "'", "''")
	if err = s.db.Exec("VACUUM INTO '" + quoted + "'").Error; err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}
func (s *Service) RestoreBackup(encoded string) error {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return errors.New("No se pudo leer el archivo de respaldo.")
	}
	if len(data) < 16 || string(data[:16]) != "SQLite format 3\x00" {
		return errors.New("El archivo no parece ser un respaldo SQLite válido.")
	}
	if err := s.db.Exec("PRAGMA wal_checkpoint(TRUNCATE)").Error; err != nil {
		return err
	}
	raw, err := s.db.DB()
	if err != nil {
		return err
	}
	if err = raw.Close(); err != nil {
		return err
	}
	_ = os.Remove(s.dbPath + "-wal")
	_ = os.Remove(s.dbPath + "-shm")
	tmp := s.dbPath + ".restore"
	if err = os.Remove(tmp); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err = os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	backup := s.dbPath + ".before-restore"
	_ = os.Remove(backup)
	if err = os.Rename(s.dbPath, backup); err != nil {
		return err
	}
	if err = os.Rename(tmp, s.dbPath); err != nil {
		_ = os.Rename(backup, s.dbPath)
		return err
	}
	db, err := repository.Open(s.dbPath)
	if err != nil {
		_ = os.Remove(s.dbPath)
		_ = os.Rename(backup, s.dbPath)
		restored, reopenErr := repository.Open(s.dbPath)
		if reopenErr == nil {
			s.db = restored
		}
		return err
	}
	s.db = db
	_ = os.Remove(backup)
	return nil
}
