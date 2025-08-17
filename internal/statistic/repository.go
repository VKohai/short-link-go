package statistic

import (
	"time"

	"github.com/vkohai/short-link/pkg/db"

	"gorm.io/datatypes"
)

const (
	GroupByDay   = "day"
	GroupByMonth = "month"
)

type Repository struct {
	*db.Db
}

func NewRepository(db *db.Db) *Repository {
	return &Repository{db}
}

func (repos *Repository) AddClick(linkId uint) {
	var stats Stat
	currDate := datatypes.Date(time.Now())
	repos.DB.Find(&stats, "link_id = ? and date = ?", linkId, currDate)

	if stats.ID == 0 {
		repos.DB.Create(&Stat{
			LinkId: linkId,
			Clicks: 1,
			Date:   currDate,
		})
		return
	}

	stats.Clicks += 1
	repos.DB.Save(stats)
}

func (repos *Repository) Get(from, to time.Time, by string) []GetStatsResponse {
	var stats []GetStatsResponse
	var periodQuery string

	switch by {
	case GroupByDay:
		periodQuery = "YYYY-MM-DD"
	case GroupByMonth:
		periodQuery = "YYYY-MM"
	default:
		return stats
	}

	repos.DB.Table("stats").
		Select("to_char(date, '"+periodQuery+"') as period, sum(clicks)").
		Where("date BETWEEN ? AND ?", from, to).
		Group("period").
		Order("period").
		Scan(&stats)

	return stats
}
