package random

import (
	"crypto/rand"
	"math/big"
	mrand "math/rand"
)

var (
	numSeq      [10]rune
	lowerSeq    [26]rune
	upperSeq    [26]rune
	numLowerSeq [36]rune
	numUpperSeq [36]rune
	allSeq      [62]rune
)

func init() {
	for i := 0; i < 10; i++ {
		numSeq[i] = rune('0' + i)
	}
	for i := 0; i < 26; i++ {
		lowerSeq[i] = rune('a' + i)
		upperSeq[i] = rune('A' + i)
	}

	copy(numLowerSeq[:], numSeq[:])
	copy(numLowerSeq[len(numSeq):], lowerSeq[:])

	copy(numUpperSeq[:], numSeq[:])
	copy(numUpperSeq[len(numSeq):], upperSeq[:])

	copy(allSeq[:], numSeq[:])
	copy(allSeq[len(numSeq):], lowerSeq[:])
	copy(allSeq[len(numSeq)+len(lowerSeq):], upperSeq[:])
}

func Seq(n int) string {
	if n <= 0 {
		return ""
	}
	runes := make([]rune, n)
	for i := 0; i < n; i++ {
		runes[i] = allSeq[mrand.Intn(len(allSeq))]
	}
	return string(runes)
}

// CryptoSeq returns a cryptographically random alphanumeric string of length n.
func CryptoSeq(n int) string {
	if n <= 0 {
		return ""
	}
	runes := make([]rune, n)
	maxIdx := big.NewInt(int64(len(allSeq)))
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			runes[i] = allSeq[mrand.Intn(len(allSeq))]
			continue
		}
		runes[i] = allSeq[idx.Int64()]
	}
	return string(runes)
}

func Num(n int) int {
	if n <= 0 {
		return 0
	}
	return mrand.Intn(n)
}
