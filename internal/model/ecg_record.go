package model

import "time"

//心电图记录表
type EcgRecord struct {
	ID              int64      `gorm:"primaryKey;autoIncrement"`
	PatientID       int64      `gorm:"not null;index:idx_patient;comment:患者ID"`
	ScreeningID     *int64     `gorm:"index:idx_screening;comment:关联筛查记录ID"`
	Hr              *int       `gorm:"type:int;comment:心率(次/分)"`
	PrInterval      *int       `gorm:"type:int;comment:P-R间期(ms)"`
	QrsDuration     *int       `gorm:"type:int;comment:QRS时限(ms)"`
	QtInterval      *int       `gorm:"type:int;comment:QT间期(ms)"`
	Rv5             *float64   `gorm:"type:decimal(4,2);comment:RV5(mV)"`
	Sv1             *float64   `gorm:"type:decimal(4,2);comment:SV1(mV)"`
	Rv5Sv1          *float64   `gorm:"type:decimal(4,2);comment:RV5+SV1(mV)"`
	StSegmentChange int8       `gorm:"type:tinyint;default:0;comment:ST段改变: 0=无, 1=压低, 2=抬高"`
	PathologicQWave int8       `gorm:"type:tinyint;default:0;comment:病理性Q波: 0=否, 1=是"`
	TWaveInversion  int8       `gorm:"type:tinyint;default:0;comment:T波倒置: 0=否, 1=是"`
	EcgDate         *time.Time `gorm:"type:date;comment:心电图日期"`
	CreatedAt       time.Time  `gorm:"not null;default:current_timestamp"`
	UpdatedAt       time.Time  `gorm:"not null;default:current_timestamp on update current_timestamp"`
}
