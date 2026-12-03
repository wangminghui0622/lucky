// Package drawengine 是 server_v2 Rust 抽奖引擎的 Go 对齐实现。
// 目标：相同 seed、pool_id、pool_version、request_id、entries 下产生完全一致的结果。
package drawengine

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
)

var (
	ErrInvalidRequest = errors.New("invalid draw request")
	ErrDuplicateEntry = errors.New("duplicate entry")
	ErrExhausted      = errors.New("entries exhausted")
)

type Entry struct {
	EntryID   uint64
	Weight    uint64
	Remaining uint32
}

type Outcome struct {
	Sequence      uint32
	EntryID       uint64
	RandomCounter uint64
}

type Result struct {
	Outcomes  []Outcome
	AuditHash string
}

// RequestSeed 在 lucky 暂未透传客户端 engine_seed 时，从 request_id 派生稳定种子。
// 该方法与 server_v2 的 seed 来源不同，但引擎选择算法和审计结构保持一致。
func RequestSeed(requestID string) []byte {
	sum := sha256.Sum256([]byte("luckybox-draw-v2/request/" + requestID))
	return sum[:]
}

// Draw 与 server_v2 app/engine/draw/src/lib.rs 的 draw() 对齐。
func Draw(requestID string, poolID, poolVersion uint64, seed []byte, count uint32, entries []Entry, quantityWeighted bool) (*Result, error) {
	if requestID == "" || poolID == 0 || poolVersion == 0 || count == 0 {
		return nil, ErrInvalidRequest
	}
	if len(seed) < 32 {
		return nil, fmt.Errorf("%w: seed must contain at least 256 bits", ErrInvalidRequest)
	}
	work := make([]Entry, len(entries))
	copy(work, entries)
	seen := make(map[uint64]struct{}, len(work))
	for _, entry := range work {
		if _, ok := seen[entry.EntryID]; ok {
			return nil, ErrDuplicateEntry
		}
		seen[entry.EntryID] = struct{}{}
	}

	outcomes := make([]Outcome, 0, count)
	var counter uint64
	for sequence := uint32(0); sequence < count; sequence++ {
		total := new(big.Int)
		for _, entry := range work {
			total.Add(total, new(big.Int).SetUint64(selectionWeight(entry, quantityWeighted)))
		}
		if total.Sign() == 0 {
			return nil, ErrExhausted
		}
		ticket := unbiased(seed, poolID, poolVersion, requestID, &counter, total)
		cumulative := new(big.Int)
		index := -1
		for i, entry := range work {
			cumulative.Add(cumulative, new(big.Int).SetUint64(selectionWeight(entry, quantityWeighted)))
			if ticket.Cmp(cumulative) < 0 {
				index = i
				break
			}
		}
		if index < 0 {
			return nil, ErrExhausted
		}
		work[index].Remaining--
		outcomes = append(outcomes, Outcome{
			Sequence:      sequence,
			EntryID:       work[index].EntryID,
			RandomCounter: counter - 1,
		})
	}
	return &Result{Outcomes: outcomes, AuditHash: auditHash(requestID, poolID, poolVersion, seed, count, entries, quantityWeighted, outcomes)}, nil
}

func selectionWeight(entry Entry, quantityWeighted bool) uint64 {
	if entry.Remaining == 0 {
		return 0
	}
	if quantityWeighted {
		return uint64(entry.Remaining)
	}
	return entry.Weight
}

func unbiased(seed []byte, poolID, poolVersion uint64, requestID string, counter *uint64, total *big.Int) *big.Int {
	max128 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))
	remainder := new(big.Int).Mod(new(big.Int).Set(max128), total)
	zone := new(big.Int).Sub(new(big.Int).Set(max128), remainder)
	for {
		h := sha256.New()
		h.Write([]byte("luckybox-draw-v2"))
		h.Write(seed)
		var encoded [8]byte
		binary.BigEndian.PutUint64(encoded[:], poolID)
		h.Write(encoded[:])
		binary.BigEndian.PutUint64(encoded[:], poolVersion)
		h.Write(encoded[:])
		var length [4]byte
		binary.BigEndian.PutUint32(length[:], uint32(len(requestID)))
		h.Write(length[:])
		h.Write([]byte(requestID))
		binary.BigEndian.PutUint64(encoded[:], *counter)
		h.Write(encoded[:])
		digest := h.Sum(nil)
		*counter = *counter + 1
		x := new(big.Int).SetBytes(digest[:16])
		if x.Cmp(zone) < 0 {
			return new(big.Int).Mod(x, total)
		}
	}
}

func auditHash(requestID string, poolID, poolVersion uint64, seed []byte, count uint32, entries []Entry, quantityWeighted bool, outcomes []Outcome) string {
	h := sha256.New()
	h.Write([]byte("luckybox-audit-v2"))
	if quantityWeighted {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	var encoded [8]byte
	binary.BigEndian.PutUint32(encoded[:4], count)
	h.Write(encoded[:4])
	binary.BigEndian.PutUint64(encoded[:], poolID)
	h.Write(encoded[:])
	binary.BigEndian.PutUint64(encoded[:], poolVersion)
	h.Write(encoded[:])
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(requestID)))
	h.Write(length[:])
	h.Write([]byte(requestID))
	seedHash := sha256.Sum256(seed)
	h.Write(seedHash[:])
	for _, entry := range entries {
		binary.BigEndian.PutUint64(encoded[:], entry.EntryID)
		h.Write(encoded[:])
		binary.BigEndian.PutUint64(encoded[:], entry.Weight)
		h.Write(encoded[:])
		binary.BigEndian.PutUint32(encoded[:4], entry.Remaining)
		h.Write(encoded[:4])
	}
	for _, outcome := range outcomes {
		binary.BigEndian.PutUint32(encoded[:4], outcome.Sequence)
		h.Write(encoded[:4])
		binary.BigEndian.PutUint64(encoded[:], outcome.EntryID)
		h.Write(encoded[:])
		binary.BigEndian.PutUint64(encoded[:], outcome.RandomCounter)
		h.Write(encoded[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}
