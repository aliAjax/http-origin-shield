package infrastructure

import (
	"encoding/json"
	"fmt"
	"os"
)

func Save(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode admission snapshot: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write admission snapshot: %w", err)
	}
	return nil
}
