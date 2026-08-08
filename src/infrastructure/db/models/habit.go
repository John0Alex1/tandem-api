package infrastructure

import (
	"time"

	"github.com/lib/pq"
)

type Habit struct {
	ID            int64         `gorm:"column:id;primaryKey;autoIncrement"`
	UserID        int64         `gorm:"column:user_id;not null"`
	Name          string        `gorm:"column:name;not null"`
	Icon          string        `gorm:"column:icon"`
	FrequencyType string        `gorm:"column:frequency_type;not null"`
	TimesPerWeek  *int16        `gorm:"column:times_per_week"`
	DaysOfWeek    pq.Int64Array `gorm:"column:days_of_week;type:smallint[]"`
	Archived      bool          `gorm:"column:archived;not null;default:false"`

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (Habit) TableName() string { return "habits" }

type HabitLog struct {
	ID      int64     `gorm:"column:id;primaryKey;autoIncrement"`
	HabitID int64     `gorm:"column:habit_id;not null"`
	UserID  int64     `gorm:"column:user_id;not null"`
	Date    time.Time `gorm:"column:date;not null"`
}

func (HabitLog) TableName() string { return "habit_logs" }
