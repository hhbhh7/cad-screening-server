package model

import "time"

//药物治疗表
type Medication struct {
	ID               int64     `gorm:"primaryKey;autoIncrement"`
	PatientID        int64     `gorm:"not null;uniqueIndex:uk_patient;comment:患者ID"`
	BetaBlockers     int8      `gorm:"type:tinyint;default:0;comment:β受体阻滞剂"`
	AceiOrArb        int8      `gorm:"type:tinyint;default:0;comment:ACEI/ARB"`
	Mra              int8      `gorm:"type:tinyint;default:0;comment:MRA(醛固酮受体拮抗剂)"`
	Diuretics        int8      `gorm:"type:tinyint;default:0;comment:利尿剂"`
	Ccb              int8      `gorm:"type:tinyint;default:0;comment:CCB(钙通道阻滞剂)"`
	Antiplatelet     int8      `gorm:"type:tinyint;default:0;comment:抗血小板药"`
	Anticoagulant    int8      `gorm:"type:tinyint;default:0;comment:抗凝药"`
	Statin           int8      `gorm:"type:tinyint;default:0;comment:他汀类"`
	Insulin          int8      `gorm:"type:tinyint;default:0;comment:胰岛素"`
	OralHypoglycemic int8      `gorm:"type:tinyint;default:0;comment:口服降糖药"`
	Glp1             int8      `gorm:"type:tinyint;default:0;comment:GLP-1受体激动剂"`
	CreatedAt        time.Time `gorm:"not null;default:current_timestamp"`
	UpdatedAt        time.Time `gorm:"not null;default:current_timestamp on update current_timestamp"`
}
