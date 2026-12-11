package match

import (
	"lucky/pkg/statekit"
)

// SessionMachine 是对对碰会话的合法状态迁移表。
// game_sessions.state 是状态事实源；写入前统一校验。
// 数据库中的 match_sessions.state 仍是唯一事实源；状态写入前统一校验。
var SessionMachine = statekit.MustMachine("match.session", []statekit.Transition{
	{From: st(MatchSessionAwaitingDestiny), To: st(MatchSessionPlaying), Name: "select_destiny"},
	{From: st(MatchSessionAwaitingDestiny), To: st(MatchSessionAwaitingSecondDestiny), Name: "select_second_destiny"},
	{From: st(MatchSessionAwaitingDestiny), To: st(MatchSessionExpired), Name: "expire"},
	{From: st(MatchSessionAwaitingSecondDestiny), To: st(MatchSessionPlaying), Name: "select_second_destiny"},
	{From: st(MatchSessionAwaitingSecondDestiny), To: st(MatchSessionExpired), Name: "expire"},
	{From: st(MatchSessionPlaying), To: st(MatchSessionSettling), Name: "settle"},
	{From: st(MatchSessionPlaying), To: st(MatchSessionCompleted), Name: "complete"},
	{From: st(MatchSessionPlaying), To: st(MatchSessionExpired), Name: "expire"},
	{From: st(MatchSessionSettling), To: st(MatchSessionCompleted), Name: "settle"},
})

func st(value int32) statekit.State { return statekit.State(value) }

func CanTransitionSession(from, to int32) bool {
	return SessionMachine.Can(statekit.State(from), statekit.State(to))
}

func IsSessionFinished(status int32) bool {
	return status == MatchSessionCompleted || status == MatchSessionExpired
}
