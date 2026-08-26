package infrastructure

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Segment struct {
	ID    int64
	Path  string
	Bytes int64
}

func DiscoverSegments(root string) ([]Segment, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read segments: %w", err)
	}
	out := make([]Segment, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimSuffix(strings.TrimPrefix(entry.Name(), "segment-"), ".dat"), 10, 64)
		if err != nil {
			info, _ := entry.Info()
			out = append(out, Segment{ID: 0, Path: filepath.Join(root, entry.Name()), Bytes: info.Size()})
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		out = append(out, Segment{ID: id, Path: filepath.Join(root, entry.Name()), Bytes: info.Size()})
	}
	return out, nil
}
