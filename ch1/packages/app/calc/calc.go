// This is our custom Package

package calc

// Exported names start with capital letters, unexported names start with small letters.

// This is an EXPORTED constant, this can be used outter packages.
const Pi = 3.14

// This is an EXPORTED function, this can be used by outter packages.
func Subtract(a, b float64) float64{
	return subtractInternal(a , b)
}

// This is an UNEXPORTED function, this can only be used inside this package.
func subtractInternal(a, b float64) float64{
	return a - b
}