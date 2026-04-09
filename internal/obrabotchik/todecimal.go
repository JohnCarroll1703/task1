package obrabotchik

import "strconv"

func ConvertBase(s string, base int) string {
	n, err := strconv.ParseInt(s, base, 64)
	if err != nil {
		return s
	}

	return strconv.Itoa(int(n))
}
