package cli

import (
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestDigest_FR024(t *testing.T) {
	a := releaseAsset{Size: 3, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("abc")))}
	for _, s := range []string{"abc", "abd", "abcX", "ab"} {
		if (verifiedCopy(io.Discard, strings.NewReader(s), a) == nil) != (s == "abc") {
			t.Fatal(s)
		}
	}
}
