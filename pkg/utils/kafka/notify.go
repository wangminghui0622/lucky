package kafka

import "sync"

// OutboxNotifyGacha 是 gacha 自建 outbox dispatcher 的本地唤醒 key。
const OutboxNotifyGacha = "gacha"

// OutboxNotifyKernelEffects 是统一 kernel_effects 发件箱 dispatcher 的唤醒 key。
const OutboxNotifyKernelEffects = "kernel_effects"

var outboxNotifyChannels sync.Map

func outboxNotifyChannel(key string) chan struct{} {
	value, _ := outboxNotifyChannels.LoadOrStore(key, make(chan struct{}, 1))
	return value.(chan struct{})
}

// OutboxNotify 返回指定 outbox 的本地唤醒通道。
func OutboxNotify(key string) <-chan struct{} {
	return outboxNotifyChannel(key)
}

// NotifyOutbox 尝试唤醒本地 outbox dispatcher；通知只做延迟优化，丢失时由 ticker 兜底。
func NotifyOutbox(key string) {
	ch := outboxNotifyChannel(key)
	select {
	case ch <- struct{}{}:
	default:
	}
}
