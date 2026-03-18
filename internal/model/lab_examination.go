package model

import "time"

//实验室检查表

type LabExamination struct {
	ID          int64    `gorm:"primaryKey;autoIncrement"`
	PatientID   int64    `gorm:"not null;index:idx_patient;comment:患者ID"`
	ScreeningID *int64   `gorm:"index:idx_screening;comment:关联筛查记录ID"`
	Wbc         *float64 `gorm:"type:decimal(5,2);comment:WBC白细胞(10^9/L)"`
	Alb         *float64 `gorm:"type:decimal(5,2);comment:白蛋白ALB(g/L)"`
	Tc          *float64 `gorm:"type:decimal(5,2);comment:总胆固醇TC(mmol/L)"`
	Tg          *float64 `gorm:"type:decimal(5,2);comment:甘油三酯TG(mmol/L)"`
	LdlC        *float64 `gorm:"type:decimal(5,2);comment:低密度脂蛋白LDL-C(mmol/L)"`
	HdlC        *float64 `gorm:"type:decimal(5,2);comment:高密度脂蛋白HDL-C(mmol/L)"`
	Creatinine  *float64 `gorm:"type:decimal(6,1);comment:肌酐(umol/L)"`
	Fbg         *float64 `gorm:"type:decimal(5,2);comment:空腹血糖FBG(mmol/L)"`
	// 血压属于每次就诊的检查结果，与筛查记录关联存储
	SBP       *int       `gorm:"type:int;comment:收缩压(mmHg)"`
	DBP       *int       `gorm:"type:int;comment:舒张压(mmHg)"`
	TestDate  *time.Time `gorm:"type:date;comment:检查日期"`
	CreatedAt time.Time  `gorm:"not null;default:current_timestamp"`
	UpdatedAt time.Time  `gorm:"not null;default:current_timestamp on update current_timestamp"`
}
