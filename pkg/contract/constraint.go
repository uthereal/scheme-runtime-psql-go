package contract

// Integer represents any signed or unsigned integer type.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Float represents any floating-point numeric type.
type Float interface {
	~float32 | ~float64
}

// Number represents any integer or floating-point numeric type.
type Number interface {
	Integer | Float
}
