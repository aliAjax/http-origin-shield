package application

import (
	"bytes"
	"context"
	"fmt"
	"io"
)

// ReadBounded streams while enforcing the configured object ceiling. It never
// trusts Content-Length, which may be absent or attacker controlled.
func ReadBounded(ctx context.Context, reader io.Reader, max int64) ([]byte, error) {
	if reader == nil {
		return []byte{}, nil
	}
	var out bytes.Buffer
	buf := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := reader.Read(buf)
		if n > 0 {
			if int64(out.Len()+n) > max {
				return nil, fmt.Errorf("object exceeds %d bytes", max)
			}
			_, _ = out.Write(buf[:n])
		}
		if err == io.EOF {
			return out.Bytes(), nil
		}
		if err != nil {
			return nil, fmt.Errorf("stream response: %w", err)
		}
	}
}
