package model

import "time"

//胸痛症状表
type ChestPain struct {
	ID          int64  `gorm:"primaryKey;autoIncrement"`
	PatientID   int64  `gorm:"not null;index:idx_patient;comment:患者ID"`
	ScreeningID *int64 `gorm:"index:idx_screening;comment:关联筛查记录ID"`
	// 疼痛部位(多选)
	LeftPrecordial int8 `gorm:"type:tinyint;default:0;comment:左胸前区"`
	RightChest     int8 `gorm:"type:tinyint;default:0;comment:右胸"`
	LeftShoulder   int8 `gorm:"type:tinyint;default:0;comment:左肩"`
	LeftUpperArm   int8 `gorm:"type:tinyint;default:0;comment:左上臂"`
	Neck           int8 `gorm:"type:tinyint;default:0;comment:颈部"`
	Back           int8 `gorm:"type:tinyint;default:0;comment:背部"`
	Abdominal      int8 `gorm:"type:tinyint;default:0;comment:腹部"`
	OtherLocation  int8 `gorm:"type:tinyint;default:0;comment:其他部位"`
	// 疼痛性质(多选)
	CrushingPain int8 `gorm:"type:tinyint;default:0;comment:压榨性疼痛"`
	DullPain     int8 `gorm:"type:tinyint;default:0;comment:闷痛"`
	SorePain     int8 `gorm:"type:tinyint;default:0;comment:酸痛"`
	BurningPain  int8 `gorm:"type:tinyint;default:0;comment:灼痛"`
	StabbingPain int8 `gorm:"type:tinyint;default:0;comment:刺痛"`
	PrickingPain int8 `gorm:"type:tinyint;default:0;comment:针刺痛"`
	// 持续时间
	Duration int8 `gorm:"type:tinyint;default:0;comment:持续时间: 0=无胸痛, 1=<1min, 2=1-15min, 3=15-30min, 4=>30min"`
	// 诱发因素
	AggravatingFactor int8 `gorm:"type:tinyint;default:0;comment:诱发因素: 0=无胸痛, 1=无明显诱因, 2=活动中, 3=活动后"`
	// 缓解因素
	RelievingFactor int8      `gorm:"type:tinyint;default:0;comment:缓解因素: 0=无胸痛, 1=无明显缓解, 2=<1min, 3=1-15min, 4=>15min含硝酸甘油"`
	CreatedAt       time.Time `gorm:"not null;default:current_timestamp"`
	UpdatedAt       time.Time `gorm:"not null;default:current_timestamp on update current_timestamp"`
}
