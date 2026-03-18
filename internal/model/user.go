package model

import "time"

//用户表
type User struct {
	ID         int64      `gorm:"primaryKey;autoIncrement"`
	Username   string     `gorm:"type:varchar(50);not null;uniqueIndex;comment:用户名"`
	Password   string     `gorm:"type:varchar(255);not null;comment:密码(bcrypt加密)"`
	RealName   *string    `gorm:"type:varchar(50);comment:真实姓名"`
	Role       int8       `gorm:"type:tinyint;not null;default:2;comment:角色: 1=管理员, 2=医生, 3=影像技师"`
	HospitalID *int64     `gorm:"index:idx_hospital;comment:所属医院ID"`
	Phone      *string    `gorm:"type:varchar(20);comment:手机号"`
	Status     int8       `gorm:"type:tinyint;not null;default:1;comment:状态: 0=禁用, 1=启用"`
	CreatedAt  time.Time  `gorm:"not null;default:current_timestamp"`
	UpdatedAt  time.Time  `gorm:"not null;default:current_timestamp on update current_timestamp"`
	DeletedAt  *time.Time `gorm:"index;default:null;comment:软删除"`
}

func (User) TableName() string {
	return "sys_user"
}
