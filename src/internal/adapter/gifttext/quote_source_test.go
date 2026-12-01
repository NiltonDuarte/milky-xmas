package gifttext

import (
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestQuoteShowsWhateverSourceItHas(t *testing.T) {
	for _, tt := range []struct {
		quote core.Quote
		want  string
	}{
		{core.Quote{Text: "a", Author: "Writer", Work: "Book"}, "🎄\n> a\n-# Writer, *Book*"},
		{core.Quote{Text: "a", Work: "Film"}, "🎄\n> a\n-# *Film*"},
		{core.Quote{Text: "a", Author: "Christmas saying"}, "🎄\n> a\n-# Christmas saying"},
	} {
		if got := Quote(tt.quote); got != tt.want {
			t.Errorf("quote = %q, want %q", got, tt.want)
		}
	}
}
