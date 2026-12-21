package instruct

import (
	"context"
	"fmt"

	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	userModel "github.com/mzjianlu/go-backstage-template/internal/model/user"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// HasFounder 报告是否已有创始人。
func HasFounder(ctx context.Context, client *model.Client) (bool, error) {
	if client == nil {
		return false, nil
	}
	_, err := client.User.Query().Where(userModel.FounderEQ(enum.FounderYes)).First(ctx)
	if err != nil {
		if model.IsNotFound(err) {
			return false, nil
		}
		logz.Error("查询创始人失败", logz.Err(err))
		return false, fmt.Errorf("查询创始人失败")
	}
	return true, nil
}

// Clear 清空角色、权限、菜单及其关联。不删除用户。
func Clear(ctx context.Context, client *model.Client) error {
	if client == nil {
		return nil
	}

	tx, err := client.Tx(ctx)
	if err != nil {
		logz.Error("开启清空事务失败", logz.Err(err))
		return fmt.Errorf("开启清空事务失败")
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()

	logz.Info("开始清空种子数据")
	tc := tx.Client()
	if err = clearRows(ctx, tc); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			logz.Error("回滚清空事务失败", logz.Err(fmt.Errorf("%w: %w", err, rerr)))
			return fmt.Errorf("回滚清空事务失败")
		}
		return err
	}
	if err = tx.Commit(); err != nil {
		logz.Error("提交清空事务失败", logz.Err(err))
		return fmt.Errorf("提交清空事务失败")
	}
	logz.Info("种子数据已清空")
	return nil
}

func clearRows(ctx context.Context, client *model.Client) error {
	steps := []struct {
		name string
		exec func() (int, error)
	}{
		{"用户角色关联", func() (int, error) { return client.UserRole.Delete().Exec(ctx) }},
		{"角色菜单关联", func() (int, error) { return client.RoleMenu.Delete().Exec(ctx) }},
		{"角色权限关联", func() (int, error) { return client.RolePermission.Delete().Exec(ctx) }},
		{"角色", func() (int, error) { return client.Role.Delete().Exec(ctx) }},
		{"权限", func() (int, error) { return client.Permission.Delete().Exec(ctx) }},
		{"菜单", func() (int, error) { return client.Menu.Delete().Exec(ctx) }},
	}
	for _, step := range steps {
		if _, err := step.exec(); err != nil {
			logz.Error("清空种子数据失败", logz.String("table", step.name), logz.Err(err))
			return fmt.Errorf("清空种子数据失败")
		}
	}
	return nil
}
