package gamekit

import "testing"

func TestRegisterModeMetadata(t *testing.T) {
	err := RegisterMode(ModeInfo{
		Code: "meta_test", NameZH: "测试玩法", NameEN: "Meta test",
		InitialState: 0, TerminalStates: []int32{2, 3},
		States: []ModeState{
			{Code: 0, NameZH: "创建", NameEN: "Created"},
			{Code: 2, NameZH: "完成", NameEN: "Done"},
		},
	})
	if err != nil {
		t.Fatalf("register mode: %v", err)
	}
	info, ok := ModeInfoByCode("meta_test")
	if !ok || info.NameZH != "测试玩法" || len(info.States) != 2 {
		t.Fatalf("unexpected mode info: %+v", info)
	}
	if !IsTerminalSessionState("meta_test", 2) || IsTerminalSessionState("meta_test", 0) {
		t.Fatal("registered terminal states not applied")
	}
	infos := ModeInfos()
	found := false
	for _, item := range infos {
		if item.Code == "meta_test" {
			found = true
		}
	}
	if !found {
		t.Fatal("registered mode missing from ModeInfos")
	}
}
