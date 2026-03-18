package model

import "time"

//既往病史表
type MedicalHistory struct {
	ID                 int64     `gorm:"primaryKey;autoIncrement"`
	PatientID          int64     `gorm:"not null;uniqueIndex:uk_patient;comment:患者ID"`
	Hypertension       int8      `gorm:"type:tinyint;default:0;comment:高血压: 0=否, 1=是"`
	DiabetesMellitus   int8      `gorm:"type:tinyint;default:0;comment:糖尿病: 0=否, 1=是"`
	Smoking            int8      `gorm:"type:tinyint;default:0;comment:吸烟: 0=否, 1=是"`
	CerebralInfarction int8      `gorm:"type:tinyint;default:0;comment:脑梗塞: 0=否, 1=是"`
	HeartFailure       int8      `gorm:"type:tinyint;default:0;comment:心力衰竭: 0=否, 1=是"`
	CreatedAt          time.Time `gorm:"not null;default:current_timestamp"`
	UpdatedAt          time.Time `gorm:"not null;default:current_timestamp on update current_timestamp"`
}
