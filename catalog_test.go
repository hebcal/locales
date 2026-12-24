package locales

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func lookupCacheLen() (n int) {
	lookupCache.Range(func(_, _ interface{}) bool { n++; return true })
	return n
}

// TestLookupCacheIsBounded: keys and locales come from callers, so remembering
// the ones that no locale translates would grow without bound.
func TestLookupCacheIsBounded(t *testing.T) {
	before := lookupCacheLen()
	for i := 0; i < 100; i++ {
		LookupTranslation(fmt.Sprintf("MEMO:8 Av %d", 5600+i), "en")
		LookupTranslation(fmt.Sprintf("8 Av %d", 5600+i), "en")
		LookupTranslation(fmt.Sprintf("8 Av %d", 5600+i), "he")
		LookupTranslation("Shabbat", fmt.Sprintf("xx-%d", i))
	}
	assert.Equal(t, before, lookupCacheLen())
}

func TestLookupMisses(t *testing.T) {
	for _, tc := range []struct {
		key, locale string
		ok          bool
	}{
		{"8 Av 5608", "en", true},
		{"8 Av 5608", "", true},
		{"8 Av 5608", "he", false},
		{"MEMO:8 Av 5608", "en", false},
		{"Shabbat", "en", true},
		{"MONTH:January", "ashkenazi", false},
		{"Shabbat", "xx", false},
		{"50%", "he", false},
		{"50%", "en", true},
	} {
		// twice: the second answer may come from the cache
		for i := 0; i < 2; i++ {
			got, ok := LookupTranslation(tc.key, tc.locale)
			assert.Equal(t, tc.key, got, tc)
			assert.Equal(t, tc.ok, ok, tc)
		}
	}
}
