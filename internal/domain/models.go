package domain

import "time"

type Product struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Name      string     `gorm:"not null;index" json:"name"`
	Code1     string     `gorm:"index" json:"code1"`
	Code2     string     `gorm:"index" json:"code2"`
	Code3     string     `gorm:"index" json:"code3"`
	Initial1  float64    `gorm:"not null;default:0" json:"initial1"`
	Initial2  float64    `gorm:"not null;default:0" json:"initial2"`
	Initial3  float64    `gorm:"not null;default:0" json:"initial3"`
	Needs     []Need     `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"-"`
	Movements []Movement `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"-"`
	CreatedAt time.Time  `json:"-"`
	UpdatedAt time.Time  `json:"-"`
}

func (p Product) InitialForCompany(company int) float64 {
	switch company {
	case 1:
		return p.Initial1
	case 2:
		return p.Initial2
	case 3:
		return p.Initial3
	default:
		return 0
	}
}

type Week struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Name      string     `gorm:"not null" json:"name"`
	Order     int        `gorm:"not null;uniqueIndex" json:"order"`
	Needs     []Need     `gorm:"foreignKey:WeekID;constraint:OnDelete:CASCADE" json:"-"`
	Movements []Movement `gorm:"foreignKey:WeekID;constraint:OnDelete:CASCADE" json:"-"`
}
type Need struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	ProductID uint    `gorm:"uniqueIndex:need_key;not null" json:"productId"`
	Company   int     `gorm:"uniqueIndex:need_key;not null" json:"company"`
	WeekID    uint    `gorm:"uniqueIndex:need_key;not null" json:"weekId"`
	Quantity  float64 `gorm:"not null" json:"quantity"`
	Product   Product `gorm:"foreignKey:ProductID" json:"-"`
	Week      Week    `gorm:"foreignKey:WeekID" json:"-"`
}
type Movement struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	ProductID uint    `gorm:"uniqueIndex:movement_key;not null" json:"productId"`
	Company   int     `gorm:"uniqueIndex:movement_key;not null" json:"company"`
	WeekID    uint    `gorm:"uniqueIndex:movement_key;not null" json:"weekId"`
	Order     float64 `gorm:"not null;default:0" json:"order"`
	InTransit float64 `gorm:"not null;default:0" json:"inTransit"`
	Product   Product `gorm:"foreignKey:ProductID" json:"-"`
	Week      Week    `gorm:"foreignKey:WeekID" json:"-"`
}
type Setting struct {
	Key   string `gorm:"primaryKey" json:"key"`
	Value string `json:"value"`
}
type PlanRow struct {
	Product Product    `json:"product"`
	Weeks   []PlanWeek `json:"weeks"`
}
type PlanWeek struct {
	Week      Week    `json:"week"`
	Need      float64 `json:"need"`
	Order     float64 `json:"order"`
	InTransit float64 `json:"inTransit"`
	Balance   float64 `json:"balance"`
}
