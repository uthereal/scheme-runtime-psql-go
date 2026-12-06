package aip160

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"go.chromium.org/luci/common/data/aip160"
)

// maxDurationSeconds is the maximum integer seconds representable in
// time.Duration without overflowing int64 nanoseconds.
const maxDurationSeconds = math.MaxInt64 / int64(time.Second)

// minDurationSeconds is the minimum integer seconds representable in
// time.Duration without underflowing int64 nanoseconds.
const minDurationSeconds = math.MinInt64 / int64(time.Second)

// CoerceArgToComparable extracts the Comparable node safely.
func CoerceArgToComparable(arg *aip160.Arg) (*aip160.Comparable, error) {
	if arg == nil {
		return nil, errors.New("missing argument")
	}
	if arg.Composite != nil {
		return nil, errors.New(
			"composite expressions in arguments not supported yet",
		)
	}
	if arg.Comparable == nil {
		return nil, errors.New("missing comparable in argument")
	}
	return arg.Comparable, nil
}

// CoerceArgToStringConstant attempts to extract a string constant from an Arg.
// The AST node must be a double-quoted string literal.
func CoerceArgToStringConstant(arg *aip160.Arg) (string, error) {
	return extractQuotedMember(arg, "string")
}

// CoerceArgToFloatConstant attempts to extract a finite float64 constant from
// an Arg AST node. The AST node must be an unquoted float value.
func CoerceArgToFloatConstant(arg *aip160.Arg) (float64, error) {
	rawVal, err := extractUnquotedMember(arg, "float")
	if err != nil {
		return 0, err
	}

	val, err := strconv.ParseFloat(rawVal, 64)
	if err != nil {
		return 0, fmt.Errorf(
			"failed to parse float literal %q -> %w",
			rawVal,
			err,
		)
	}
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, fmt.Errorf("non-finite float literal %q", rawVal)
	}

	return val, nil
}

// CoerceArgToIntConstant attempts to extract an integer constant from an Arg.
func CoerceArgToIntConstant(arg *aip160.Arg) (int64, error) {
	rawVal, err := extractUnquotedMember(arg, "int")
	if err != nil {
		return 0, err
	}

	val, err := strconv.ParseInt(rawVal, 10, 64)
	if err != nil {
		return 0, fmt.Errorf(
			"failed to parse int literal %q -> %w",
			rawVal,
			err,
		)
	}

	return val, nil
}

// CoerceArgToBoolConstant attempts to extract a boolean constant from an Arg.
func CoerceArgToBoolConstant(arg *aip160.Arg) (bool, error) {
	rawVal, err := extractUnquotedMember(arg, "bool")
	if err != nil {
		return false, err
	}

	switch rawVal {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean value %q", rawVal)
	}
}

// CoerceArgToTimestampConstant attempts to extract a time.Time constant from
// an Arg AST node. The AST node must be a double-quoted RFC3339 string;
// sub-microsecond precision is truncated to match PostgreSQL timestamps.
func CoerceArgToTimestampConstant(arg *aip160.Arg) (time.Time, error) {
	rawVal, err := extractQuotedMember(arg, "timestamp")
	if err != nil {
		return time.Time{}, err
	}
	if rawVal == "" {
		return time.Time{}, errors.New("empty timestamp literal")
	}

	t, err := time.Parse(time.RFC3339Nano, rawVal)
	if err != nil {
		return time.Time{}, fmt.Errorf(
			"invalid timestamp format %q -> %w",
			rawVal,
			err,
		)
	}

	return t.Truncate(time.Microsecond), nil
}

// CoerceArgToDurationConstant attempts to extract a time.Duration constant
// from an Arg. It supports double-quoted Go duration strings (e.g., "10s",
// "1m"), unquoted AIP-160 second literals (e.g., 20s, 1.5s), or unquoted
// float/int seconds.
func CoerceArgToDurationConstant(arg *aip160.Arg) (time.Duration, error) {
	cmp, err := CoerceArgToComparable(arg)
	if err != nil {
		return 0, fmt.Errorf("failed to coerce arg -> %w", err)
	}
	if cmp.Member == nil || cmp.Member.Value == nil {
		return 0, errors.New("invalid duration comparable")
	}

	if cmp.Member.Value.Quoted {
		if len(cmp.Member.Fields) > 0 {
			return 0, fmt.Errorf(
				"field navigation not supported in duration literal %q",
				cmp.Member.Input(),
			)
		}
		rawVal := cmp.Member.Value.Value
		d, err := time.ParseDuration(rawVal)
		if err != nil {
			return 0, fmt.Errorf(
				"failed to parse duration string %q -> %w",
				rawVal,
				err,
			)
		}
		return d, nil
	}

	rawVal := cmp.Member.Input()
	if strings.HasSuffix(rawVal, "s") {
		d, err := time.ParseDuration(rawVal)
		if err == nil {
			return d, nil
		}
	}

	valInt, err := strconv.ParseInt(rawVal, 10, 64)
	if err == nil {
		if valInt > maxDurationSeconds || valInt < minDurationSeconds {
			return 0, fmt.Errorf("duration literal %q overflows", rawVal)
		}
		return time.Duration(valInt) * time.Second, nil
	}

	valFloat, err := strconv.ParseFloat(rawVal, 64)
	if err == nil {
		if math.IsNaN(valFloat) || math.IsInf(valFloat, 0) {
			return 0, fmt.Errorf("non-finite duration literal %q", rawVal)
		}
		ns := valFloat * float64(time.Second)
		if ns >= float64(math.MaxInt64) || ns < float64(math.MinInt64) {
			return 0, fmt.Errorf("duration literal %q overflows", rawVal)
		}
		return time.Duration(ns), nil
	}

	return 0, fmt.Errorf("invalid duration format %q", rawVal)
}

// CoerceArgToNumericConstant attempts to extract a finite exact decimal
// constant (pgtype.Numeric) from an Arg.
func CoerceArgToNumericConstant(arg *aip160.Arg) (pgtype.Numeric, error) {
	var n pgtype.Numeric
	rawVal, err := extractUnquotedMember(arg, "decimal")
	if err != nil {
		return n, err
	}

	err = n.Scan(rawVal)
	if err != nil {
		return n, fmt.Errorf(
			"failed to parse decimal literal %q -> %w",
			rawVal,
			err,
		)
	}
	if !n.Valid || n.NaN || n.InfinityModifier != pgtype.Finite {
		return pgtype.Numeric{}, fmt.Errorf(
			"non-finite decimal literal %q",
			rawVal,
		)
	}

	return n, nil
}

// extractQuotedMember extracts a double-quoted member literal without field
// navigation.
func extractQuotedMember(arg *aip160.Arg, kind string) (string, error) {
	cmp, err := CoerceArgToComparable(arg)
	if err != nil {
		return "", fmt.Errorf("failed to coerce arg -> %w", err)
	}
	if cmp.Member == nil {
		return "", fmt.Errorf("invalid %s comparable -> member missing", kind)
	}
	if cmp.Member.Value == nil {
		return "", fmt.Errorf("invalid %s comparable -> value missing", kind)
	}
	if !cmp.Member.Value.Quoted {
		return "", fmt.Errorf(
			"expected double-quoted %s literal but found unquoted value %q",
			kind,
			cmp.Member.Input(),
		)
	}
	if len(cmp.Member.Fields) > 0 {
		return "", fmt.Errorf(
			"field navigation not supported in %s literal %q",
			kind,
			cmp.Member.Input(),
		)
	}
	return cmp.Member.Value.Value, nil
}

// extractUnquotedMember extracts a non-empty unquoted member literal.
func extractUnquotedMember(arg *aip160.Arg, kind string) (string, error) {
	cmp, err := CoerceArgToComparable(arg)
	if err != nil {
		return "", fmt.Errorf("failed to coerce arg -> %w", err)
	}
	if cmp.Member == nil {
		return "", fmt.Errorf("invalid %s comparable -> member missing", kind)
	}
	if cmp.Member.Value == nil {
		return "", fmt.Errorf("invalid %s comparable -> value missing", kind)
	}
	if cmp.Member.Value.Quoted {
		return "", fmt.Errorf(
			"expected an unquoted %s literal but found string %q",
			kind,
			cmp.Member.Value.Value,
		)
	}
	rawVal := cmp.Member.Input()
	if rawVal == "" {
		return "", fmt.Errorf("empty %s literal", kind)
	}
	return rawVal, nil
}
