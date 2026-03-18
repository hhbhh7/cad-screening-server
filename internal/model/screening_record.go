package model

import "time"

//筛查记录表
type ScreeningRecord struct {
	ID          int64  `gorm:"primaryKey;autoIncrement"`
	ScreeningNo string `gorm:"type:varchar(50);not null;uniqueIndex;comment:筛查编号"`
	PatientID   int64  `gorm:"not null;index:idx_patient;comment:患者ID"`
	DoctorID    *int64 `gorm:"comment:负责医生ID"`
	HospitalID  *int64 `gorm:"comment:筛查医院ID"`
	// 筛查状态
	Status int8 `gorm:"type:tinyint;not null;default:0;index:idx_status;comment:状态: 0=待完善资料, 1=资料已完善, 2=算法处理中, 3=已出结果, 4=已审核, 5=已生成报告"`
	// 算法调用相关
	AlgorithmVersion  *string    `gorm:"type:varchar(50);comment:算法版本号"`
	AlgorithmCalledAt *time.Time `gorm:"comment:算法调用时间"`
	AlgorithmCostMs   *int       `gorm:"type:int;comment:算法耗时(毫秒)"`
	// 筛查结果
	CadProbability *float64 `gorm:"type:decimal(5,4);comment:CAD概率(0-1)"`
	CadResult      *int8    `gorm:"type:tinyint;comment:筛查结果: 0=正常(Non-CAD), 1=冠心病(CAD)"`
	RiskLevel      *int8    `gorm:"type:tinyint;comment:风险等级: 1=低风险, 2=中风险, 3=高风险"`
	// CAD consortium临床评分
	CadConsortiumScore *float64 `gorm:"type:decimal(5,2);comment:CAD consortium预测概率(%)"`
	// 审核
	ReviewedBy    *int64     `gorm:"comment:审核医生ID"`
	ReviewedAt    *time.Time `gorm:"comment:审核时间"`
	ReviewComment *string    `gorm:"type:text;comment:审核意见"`
	// 报告
	ReportPath    *string    `gorm:"type:varchar(500);comment:报告PDF路径"`
	ScreeningDate *time.Time `gorm:"type:date;index:idx_date;comment:筛查日期"`
	CreatedAt     time.Time  `gorm:"not null;default:current_timestamp"`
	UpdatedAt     time.Time  `gorm:"not null;default:current_timestamp on update current_timestamp"`
	DeletedAt     *time.Time `gorm:"default:null"`
}
