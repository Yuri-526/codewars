package kata

import "math"

func FindNextSquare(sq int64) int64 {

	temp := int64(math.Sqrt(float64(sq)))

	if temp*temp == sq {
		temp += 1
		return temp * temp
	}

	return -1
}
