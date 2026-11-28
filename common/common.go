package common

import(
	"cmp"
)

func AnyMin[Type cmp.Ordered](a, b Type) Type {
	if a < b {
		return a
	}
	return b
}

func AnyMax[Type cmp.Ordered](a, b Type) Type {
	if a > b {
		return a
	}
	return b
}

func Between[Type cmp.Ordered](smallest, request, largest Type) Type {
	bounded := AnyMax(smallest, AnyMin(request, largest))
	return bounded
}

// abs returns the absolute value of x.
func Abs(x int16) int16 {
    if x < 0 {
        return -x
    }
    return x
}

// sign returns 1 if x is positive, -1 if negative, and 0 if zero.
func Sign(x int16) int16 {
    if x > 0 {
        return 1
    } else if x < 0 {
        return -1
    }
    return 0
}
