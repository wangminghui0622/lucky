package match

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
)

// 以下洗牌算法按确定性种子生成牌堆。
type deckPlan struct {
	Strategy     int // 0 uniform, 1 dynamic, 2 exact
	Weights      [9]uint32
	HasWeights   bool
	ExactMin     uint32
	ExactMax     uint32
	AttemptLimit uint32
}

type matchRNG struct {
	seed    [32]byte
	counter uint64
}

func (r *matchRNG) next() uint64 {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], r.counter)
	r.counter++
	input := append(r.seed[:], counter[:]...)
	digest := sha256.Sum256(input)
	return binary.BigEndian.Uint64(digest[:8])
}

func (r *matchRNG) uint64n(n uint64) uint64 {
	limit := ^uint64(0) - (^uint64(0) % n)
	for {
		value := r.next()
		if value < limit {
			return value % n
		}
	}
}

func parseDeckPlan(configJSON string) deckPlan {
	var cfg struct {
		DeckStrategy      string   `json:"deckStrategy"`
		PatternWeights    []uint32 `json:"patternWeights"`
		ExactMinPairCount uint32   `json:"exactMinPairCount"`
		ExactMaxPairCount uint32   `json:"exactMaxPairCount"`
		ExactAttemptLimit uint32   `json:"exactAttemptLimit"`
	}
	_ = json.Unmarshal([]byte(configJSON), &cfg)
	plan := deckPlan{
		ExactMin: cfg.ExactMinPairCount, ExactMax: cfg.ExactMaxPairCount,
		AttemptLimit: cfg.ExactAttemptLimit,
	}
	switch cfg.DeckStrategy {
	case "DYNAMIC":
		plan.Strategy = 1
	case "EXACT":
		plan.Strategy = 2
	default:
		plan.Strategy = 0
	}
	if len(cfg.PatternWeights) == 9 {
		allOne := true
		for i, w := range cfg.PatternWeights {
			plan.Weights[i] = w
			if w != 1 {
				allOne = false
			}
		}
		plan.HasWeights = true
		// 后台默认会下发 9 个 1；等权等价于均匀洗牌，保持 UNIFORM 语义。
		if plan.Strategy == 0 && !allOne {
			plan.Strategy = 1
		}
	}
	return plan
}

func validateDeckConfig(configJSON string, maxPairs int32) error {
	var cfg struct {
		DeckStrategy      string   `json:"deckStrategy"`
		PatternWeights    []uint32 `json:"patternWeights"`
		ExactMinPairCount uint32   `json:"exactMinPairCount"`
		ExactMaxPairCount uint32   `json:"exactMaxPairCount"`
		ExactAttemptLimit uint32   `json:"exactAttemptLimit"`
	}
	if err := json.Unmarshal([]byte(defaultJSON(configJSON)), &cfg); err != nil {
		return err
	}
	strategy := cfg.DeckStrategy
	switch strategy {
	case "", "UNSPECIFIED":
		strategy = ""
	case "DYNAMIC", "EXACT", "UNIFORM":
	default:
		return errors.New("invalid memory match deck strategy")
	}
	if len(cfg.PatternWeights) > 0 {
		if len(cfg.PatternWeights) != 9 {
			return errors.New("memory match pattern weights must cover nine patterns")
		}
		for _, weight := range cfg.PatternWeights {
			if weight == 0 {
				return errors.New("memory match pattern weight must be positive")
			}
		}
	}
	if strategy == "DYNAMIC" && len(cfg.PatternWeights) == 0 {
		return errors.New("dynamic memory match deck requires nine pattern weights")
	}
	if strategy == "EXACT" {
		if cfg.ExactMinPairCount > cfg.ExactMaxPairCount || int32(cfg.ExactMaxPairCount) > maxPairs {
			return errors.New("invalid memory match exact deck target")
		}
		if cfg.ExactAttemptLimit != 0 && (cfg.ExactAttemptLimit < 1 || cfg.ExactAttemptLimit > 64) {
			return errors.New("memory match exact attempt limit must be 1..64")
		}
	}
	return nil
}

func matchRoundSeed(seed []byte, sessionID int64, roundNo int32) [32]byte {
	material := append([]byte("memory-match/v1/round"), seed...)
	var identity [12]byte
	binary.BigEndian.PutUint64(identity[:8], uint64(sessionID))
	binary.BigEndian.PutUint32(identity[8:], uint32(roundNo))
	material = append(material, identity[:]...)
	return sha256.Sum256(material)
}

func shuffleMatchDeck(rng *matchRNG) []int32 {
	deck := make([]int32, 54)
	for i := range deck {
		deck[i] = int32(i + 1)
	}
	for i := len(deck) - 1; i > 0; i-- {
		j := int(rng.uint64n(uint64(i + 1)))
		deck[i], deck[j] = deck[j], deck[i]
	}
	return deck
}

func weightedMatchDeck(rng *matchRNG, weights [9]uint32) ([]int32, error) {
	cards := make([]int32, 54)
	cardWeights := make([]uint64, 54)
	for i := range cards {
		cards[i] = int32(i + 1)
		cardWeights[i] = uint64(weights[(cards[i]-1)/6])
	}
	deck := make([]int32, 54)
	for placed := 0; placed < len(deck); placed++ {
		var sum uint64
		for _, weight := range cardWeights {
			sum += weight
		}
		if sum == 0 {
			return nil, errors.New("match pattern weight must be positive")
		}
		pick := rng.uint64n(sum)
		var acc uint64
		index := len(cards) - 1
		for i, weight := range cardWeights {
			acc += weight
			if pick < acc {
				index = i
				break
			}
		}
		deck[placed] = cards[index]
		last := len(cards) - 1
		cards[index], cardWeights[index] = cards[last], cardWeights[last]
		cards, cardWeights = cards[:last], cardWeights[:last]
	}
	return deck, nil
}

func dealMatchDeck(seed []byte, sessionID int64, roundNo int32, maxPairs, destiny, second int32, plan deckPlan, buffActive bool) ([]int32, [32]byte, error) {
	roundSeed := matchRoundSeed(seed, sessionID, roundNo)
	if plan.Strategy == 2 {
		deck, err := exactMatchDeck(roundSeed, maxPairs, destiny, second, plan, buffActive)
		return deck, roundSeed, err
	}
	rng := &matchRNG{seed: roundSeed}
	if plan.HasWeights && plan.Strategy != 0 {
		deck, err := weightedMatchDeck(rng, plan.Weights)
		return deck, roundSeed, err
	}
	return shuffleMatchDeck(rng), roundSeed, nil
}

func exactMatchDeck(roundSeed [32]byte, maxPairs, destiny, second int32, plan deckPlan, buffActive bool) ([]int32, error) {
	limit := plan.AttemptLimit
	if limit == 0 {
		limit = 32
	}
	var best []int32
	bestDistance := ^uint32(0)
	for attempt := uint32(0); attempt < limit; attempt++ {
		var encoded [4]byte
		binary.BigEndian.PutUint32(encoded[:], attempt)
		material := append([]byte("memory-match/v1/deck-attempt"), roundSeed[:]...)
		material = append(material, encoded[:]...)
		attemptSeed := sha256.Sum256(material)
		rng := &matchRNG{seed: attemptSeed}
		var deck []int32
		var err error
		if plan.HasWeights {
			deck, err = weightedMatchDeck(rng, plan.Weights)
		} else {
			deck = shuffleMatchDeck(rng)
		}
		if err != nil {
			return nil, err
		}
		count := simulatePairCount(deck, maxPairs, destiny, second, buffActive)
		distance := pairDistance(count, plan.ExactMin, plan.ExactMax)
		if best == nil || distance < bestDistance {
			best, bestDistance = deck, distance
		}
		if distance == 0 {
			return deck, nil
		}
	}
	if best == nil {
		return nil, errors.New("memory match exact deck was not generated")
	}
	return best, nil
}

func simulatePairCount(deck []int32, maxPairs, destiny, second int32, buffActive bool) uint32 {
	hand := append([]int32(nil), deck[:9]...)
	drawPos := 9
	availableDestiny := 0
	for _, card := range hand {
		if int32((card-1)/6+1) == destiny {
			availableDestiny++
		}
	}
	var pairs uint32
	for pairs < uint32(maxPairs) {
		first, secondCard, ok := firstPair(hand)
		if ok {
			hand = removeCard(hand, secondCard)
			hand = removeCard(hand, first)
			pairs++
			pattern := int32((first-1)/6 + 1)
			if pattern == destiny && (second == destiny || buffActive) {
				availableDestiny++
			}
			if drawPos < len(deck) && len(hand) < 9 {
				card := deck[drawPos]
				drawPos++
				hand = append(hand, card)
				if int32((card-1)/6+1) == destiny {
					availableDestiny++
				}
			}
			continue
		}
		if availableDestiny == 0 || drawPos >= len(deck) || len(hand) >= 9 {
			break
		}
		availableDestiny--
		card := deck[drawPos]
		drawPos++
		hand = append(hand, card)
		if int32((card-1)/6+1) == destiny {
			availableDestiny++
		}
	}
	return pairs
}

func firstPair(hand []int32) (int32, int32, bool) {
	for pattern := int32(1); pattern <= 9; pattern++ {
		var first int32
		for _, card := range hand {
			if (card-1)/6+1 != pattern {
				continue
			}
			if first == 0 {
				first = card
			} else {
				return first, card, true
			}
		}
	}
	return 0, 0, false
}

func removeCard(hand []int32, card int32) []int32 {
	for i, c := range hand {
		if c == card {
			return append(hand[:i], hand[i+1:]...)
		}
	}
	return hand
}

func pairDistance(count, min, max uint32) uint32 {
	if count < min {
		return min - count
	}
	if count > max {
		return count - max
	}
	return 0
}
