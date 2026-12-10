// Package statekit 提供轻量状态机模型：只负责声明合法迁移和校验，
// 不绑定数据库或具体业务，数据库落库由各业务在自己的事务里完成。
package statekit

import (
	"errors"
	"fmt"
	"sort"
)

var ErrInvalidTransition = errors.New("invalid state transition")

type State int32

type Transition struct {
	From State
	To   State
	Name string
}

type Machine struct {
	name        string
	transitions map[State]map[State]struct{}
}

func NewMachine(name string, transitions []Transition) (*Machine, error) {
	if name == "" {
		return nil, fmt.Errorf("state machine name is required")
	}
	m := &Machine{name: name, transitions: make(map[State]map[State]struct{})}
	for _, transition := range transitions {
		if transition.From == transition.To {
			return nil, fmt.Errorf("%s: self transition %d is not allowed", name, transition.From)
		}
		targets, ok := m.transitions[transition.From]
		if !ok {
			targets = make(map[State]struct{})
			m.transitions[transition.From] = targets
		}
		if _, exists := targets[transition.To]; exists {
			return nil, fmt.Errorf("%s: duplicate transition %d -> %d", name, transition.From, transition.To)
		}
		targets[transition.To] = struct{}{}
	}
	return m, nil
}

func MustMachine(name string, transitions []Transition) *Machine {
	m, err := NewMachine(name, transitions)
	if err != nil {
		panic(err)
	}
	return m
}

func (m *Machine) Name() string { return m.name }

// Can 判断迁移是否合法。相同状态视为幂等更新，允许通过。
func (m *Machine) Can(from, to State) bool {
	if from == to {
		return true
	}
	targets, ok := m.transitions[from]
	if !ok {
		return false
	}
	_, ok = targets[to]
	return ok
}

// Allowed 返回从当前状态允许到达的状态（不包含自身）。
func (m *Machine) Allowed(from State) []State {
	targets := m.transitions[from]
	out := make([]State, 0, len(targets))
	for target := range targets {
		out = append(out, target)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// IsTerminal 判断状态是否没有后续迁移。
func (m *Machine) IsTerminal(state State) bool {
	return len(m.transitions[state]) == 0
}

// Validate 返回统一的非法迁移错误。
func (m *Machine) Validate(from, to State) error {
	if m.Can(from, to) {
		return nil
	}
	return fmt.Errorf("%w: %s %d -> %d", ErrInvalidTransition, m.name, from, to)
}
