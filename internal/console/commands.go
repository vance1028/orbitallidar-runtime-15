package console

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func (s *Store) ClearanceOrderPage(ctx context.Context, current, size int) (Page[ClearanceOrder], error) {
	current, size, offset := pageBounds(current, size)
	page := Page[ClearanceOrder]{Records: make([]ClearanceOrder, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT o.id,o.clearance_order_no,o.orbital_station_id,e.title,o.airspace_profile_id,svc.name,o.station_operator_id,coalesce(w.name,''),o.scheduled_at,o.status,o.remark,o.version
		FROM console_command_orders o JOIN console_orbital_stations e ON e.id=o.orbital_station_id JOIN console_airspace_profiles svc ON svc.id=o.airspace_profile_id
		LEFT JOIN console_station_operators w ON w.id=o.station_operator_id ORDER BY o.created_at DESC LIMIT $1 OFFSET $2`, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询修复工单列表: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item ClearanceOrder
		if err := rows.Scan(&item.ID, &item.ClearanceOrderNo, &item.OrbitalStationID, &item.OrbitalStationTitle, &item.AirspaceProfileID, &item.MitigationProcedureName, &item.StationOperatorID, &item.StationOperatorName, &item.ScheduledAt, &item.Status, &item.Remark, &item.Version); err != nil {
			return page, fmt.Errorf("读取修复工单信息: %w", err)
		}
		page.Records = append(page.Records, item)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_command_orders`).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计修复工单数量: %w", err)
	}
	return page, rows.Err()
}

func (s *Store) CreateClearanceOrder(ctx context.Context, item ClearanceOrder) (ClearanceOrder, error) {
	item.ID = uuid.NewString()
	item.ClearanceOrderNo = fmt.Sprintf("RESTORE-%s", time.Now().UTC().Format("20060102150405.000000"))
	item.Status = 0
	item.Version = 1
	_, err := s.pool.Exec(ctx, `INSERT INTO console_command_orders(id,clearance_order_no,orbital_station_id,airspace_profile_id,station_operator_id,scheduled_at,status,remark,version)
		VALUES($1,$2,$3,$4,$5,$6,0,$7,1)`, item.ID, item.ClearanceOrderNo, item.OrbitalStationID, item.AirspaceProfileID, item.StationOperatorID, item.ScheduledAt, item.Remark)
	return item, wrap("创建修复工单", err)
}

func (s *Store) UpdateClearanceOrderStatus(ctx context.Context, id string, next int) error {
	allowed := map[int][]int{1: {0}, 2: {1}, 3: {0}}
	from, ok := allowed[next]
	if !ok {
		return fmt.Errorf("不支持的修复工单状态")
	}
	tag, err := s.pool.Exec(ctx, `UPDATE console_command_orders SET status=$1,version=version+1,updated_at=now() WHERE id=$2 AND status=ANY($3)`, next, id, from)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("修复工单状态已变化，请刷新后重试")
	}
	return wrap("更新修复工单状态", err)
}
