package sales

import (
	"context"

	"ieat-backend/internal/entity"

	"gorm.io/gorm"
)

type Repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repo { return &Repo{db: db} }

const dailySalesQuery = `
	with days as (
	select (now() at time zone 'Asia/Bangkok')::date - g as day 
	from generate_series(0,?-1) as g
	)
	select to_char(day,'YYYY-MM-DD') as date,
	coalesce(sum(o.total),0)::bigint as total
	from days d 
	left join orders o 
		on (o.created_at::date at time zone 'Asia/Bangkok') = day
		and o.deleted_at is null
	join restaurants r 
		on o.restaurant_id = r.id
	join users u 
		on u.restaurant_id = r.id
		and u.email = ?
	group by d.day
	order by day desc`

func (r *Repo) GetDailySales(ctx context.Context, email string, days int) ([]entity.DailySales, error) {
	rows := make([]entity.DailySales, 0, days)
	if err := r.db.WithContext(ctx).Raw(dailySalesQuery, days, email).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *Repo) GetTopMenus(ctx context.Context, email string, date string, limit int) ([]entity.TopMenu, error) {
	rows := make([]entity.TopMenu, 0, limit)
	err := r.db.WithContext(ctx).
		Table("orders o").
		Select("m.id, m.name, SUM(price)::bigint AS total").
		Joins("JOIN order_menus om ON om.order_id = o.id").
		Joins("JOIN menus m ON m.id = om.menu_id").
		Joins("JOIN users u ON u.restaurant_id = o.restaurant_id").
		Where("u.email = ?", email).
		Where("(o.created_at AT TIME ZONE 'Asia/Bangkok')::date = ?::date", date).
		Group("m.id, m.name").
		Order("total DESC, m.id").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}
