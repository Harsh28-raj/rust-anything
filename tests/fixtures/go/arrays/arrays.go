// Package arrays takes and returns fixed-size arrays.
package arrays

// Rev returns the four values in reverse order.
func Rev(a [4]int) [4]int {
	return [4]int{a[3], a[2], a[1], a[0]}
}

// Digest folds the bytes of s into 32 bytes.
func Digest(s string) [32]byte {
	var d [32]byte
	for i := 0; i < len(s); i++ {
		d[i%32] ^= s[i]
		d[(i*7+3)%32] += s[i]
	}
	return d
}
