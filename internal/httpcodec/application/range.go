package application

import (
	"fmt"
	"strconv"
	"strings"

	codec "github.com/enterprise-labs/http-origin-shield/internal/httpcodec/domain"
)

func ParseSingleRange(value string, size int64) (codec.ByteRange, error) {
	if value == "" {
		return codec.ByteRange{Start: 0, End: size - 1}, nil
	}
	if !strings.HasPrefix(strings.ToLower(value), "bytes=") {
		return codec.ByteRange{}, fmt.Errorf("only bytes range supported")
	}
	spec := strings.TrimSpace(value[6:])
	if strings.Contains(spec, ",") {
		return codec.ByteRange{}, fmt.Errorf("multiple ranges unsupported")
	}
	parts := strings.SplitN(spec, "-", 2)
	if len(parts) != 2 {
		return codec.ByteRange{}, fmt.Errorf("malformed range")
	}
	if parts[0] == "" {
		suffix, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || suffix <= 0 {
			return codec.ByteRange{}, fmt.Errorf("invalid suffix")
		}
		if suffix > size {
			suffix = size
		}
		return codec.ByteRange{Start: size - suffix, End: size - 1}, nil
	}
	start, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || start < 0 || start >= size {
		return codec.ByteRange{}, fmt.Errorf("start out of bounds")
	}
	end := size - 1
	if parts[1] != "" {
		end, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil || end < start {
			return codec.ByteRange{}, fmt.Errorf("invalid end")
		}
		if end >= size {
			end = size - 1
		}
	}
	return codec.ByteRange{Start: start, End: end}, nil
}

func ContentRange(r codec.ByteRange, size int64) string {
	return fmt.Sprintf("bytes %d-%d/%d", r.Start, r.End, size)
}
