package role

import "time"

// rolePageRow 角色分页行，含 left join 出来的菜单。
type rolePageRow struct {
	ID          int64     `sql:"id"`
	Name        string    `sql:"name"`
	Code        string    `sql:"code"`
	Description string    `sql:"description"`
	Status      int64     `sql:"status"`
	CreatedAt   time.Time `sql:"created_at"`
	MenuID      int64     `sql:"menu_id"`
	ParentID    int64     `sql:"parent_id"`
	MenuName    string    `sql:"menu_name"`
	Type        int64     `sql:"type"`
	Path        string    `sql:"path"`
	Sort        int64     `sql:"sort"`
}
