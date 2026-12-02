package walletreset

import (
	"strconv"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
)

func toTask(task *ops.WalletResetTask) types.WalletResetTaskResp {
	out := types.WalletResetTaskResp{
		Enabled: task.Enabled, ResetAmountFen: task.ResetAmountFen,
		Users: make([]types.WalletResetUserResp, 0, len(task.Users)),
	}
	for _, user := range task.Users {
		out.Users = append(out.Users, types.WalletResetUserResp{
			UserId: strconv.FormatUint(user.UserId, 10), Nickname: user.Nickname,
			Avatar: user.Avatar, BalanceFen: user.BalanceFen,
		})
	}
	return out
}
