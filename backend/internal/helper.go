package internal

// encoding code
const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const base = uint64(len(alphabet))
const minSeven uint64 = 56_800_235_584

func EncodeBase62(num uint64) string {
	num = num + minSeven
	if num == 0 {
		return string(alphabet[0])
	}

	var encoded []byte
	for num > 0 {
		rem := num % base
		num = num / base
		encoded = append(encoded, alphabet[rem])
	}

	//reverse slice in-place
	for i, j := 0, len(encoded)-1; i < j; i, j = i+1, j-1 {
		encoded[i], encoded[j] = encoded[j], encoded[i]
	}

	return string(encoded)
}
