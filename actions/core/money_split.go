package core

import (
	"math/big"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/numeric"
)

type WeightBucket struct {
	ID     int64
	Weight int64
}

func DecimalToCents(d numeric.Decimal) int64 {
	s := d.Round(2).String()
	parts := strings.SplitN(s, ".", 2)
	joined := parts[0]
	if len(parts) == 2 {
		joined += parts[1]
	} else {
		joined += "00"
	}
	v, err := strconv.ParseInt(joined, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func CentsToDecimal(cents int64) numeric.Decimal {
	return numeric.New(cents, 2)
}

func PercentToBasisPoints(pct numeric.Decimal) int64 {
	return DecimalToCents(pct)
}

// AllocateCentsLargestRemainder splits totalCents across weighted buckets so the allocated
// parts always add up to totalCents. Ties break by larger weight, then lower bucket ID.
func AllocateCentsLargestRemainder(totalCents int64, buckets []WeightBucket) map[int64]int64 {
	out := make(map[int64]int64, len(buckets))
	if len(buckets) == 0 {
		return out
	}

	var totalWeight int64
	for _, b := range buckets {
		if b.Weight > 0 {
			totalWeight += b.Weight
		}
		out[b.ID] = 0
	}
	if totalWeight <= 0 || totalCents == 0 {
		return out
	}

	sign := int64(1)
	absTotal := totalCents
	if absTotal < 0 {
		sign = -1
		absTotal = -absTotal
	}

	type part struct {
		id        int64
		weight    int64
		floor     int64
		remainder int64
	}

	totalW := big.NewInt(totalWeight)
	absBig := big.NewInt(absTotal)
	parts := make([]part, 0, len(buckets))
	var sumFloor int64

	for _, b := range buckets {
		if b.Weight <= 0 {
			continue
		}
		num := new(big.Int).Mul(absBig, big.NewInt(b.Weight))
		q, rem := new(big.Int), new(big.Int)
		q.QuoRem(num, totalW, rem)
		fl := q.Int64()
		sumFloor += fl
		parts = append(parts, part{id: b.ID, weight: b.Weight, floor: fl, remainder: rem.Int64()})
	}

	leftover := absTotal - sumFloor
	sort.Slice(parts, func(i, j int) bool {
		if parts[i].remainder != parts[j].remainder {
			return parts[i].remainder > parts[j].remainder
		}
		if parts[i].weight != parts[j].weight {
			return parts[i].weight > parts[j].weight
		}
		return parts[i].id < parts[j].id
	})

	for i := range parts {
		amt := parts[i].floor
		if int64(i) < leftover {
			amt++
		}
		out[parts[i].id] = sign * amt
	}

	return out
}

// AllocateEvenCentsFloorToFirst divides total evenly across count parts, putting any leftover
// cents onto the earliest parts (matching Brick\Money FloorToFirst).
func AllocateEvenCentsFloorToFirst(total numeric.Decimal, count int) []numeric.Decimal {
	if count <= 0 {
		return nil
	}
	cents := DecimalToCents(total)
	sign := int64(1)
	if cents < 0 {
		sign = -1
		cents = -cents
	}
	base := cents / int64(count)
	rem := cents % int64(count)
	out := make([]numeric.Decimal, count)
	for i := range count {
		part := base
		if int64(i) < rem {
			part++
		}
		out[i] = CentsToDecimal(sign * part)
	}
	return out
}

// AllocateDecimalByWeights splits total across positive weights using largest-remainder allocation.
func AllocateDecimalByWeights(total numeric.Decimal, weights []numeric.Decimal) []numeric.Decimal {
	if len(weights) == 0 {
		return nil
	}
	buckets := make([]WeightBucket, len(weights))
	for i, w := range weights {
		c := DecimalToCents(w)
		if c < 1 {
			c = 1
		}
		buckets[i] = WeightBucket{ID: int64(i), Weight: c}
	}
	allocated := AllocateCentsLargestRemainder(DecimalToCents(total), buckets)
	out := make([]numeric.Decimal, len(weights))
	for i := range weights {
		out[i] = CentsToDecimal(allocated[int64(i)])
	}
	return out
}
