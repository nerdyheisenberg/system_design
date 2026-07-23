package store

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/configwave/configwave/pkg/config"
)

// encodedItem is the JSON-serializable representation of a config item.
// We use a separate struct for encoding to:
//   - Control the serialization format precisely
//   - Handle time.Time serialization consistently (RFC3339)
//   - Decouple the storage format from the domain type
type encodedItem struct {
	ID          string            `json:"id"`
	Namespace   string            `json:"namespace"`
	Key         string            `json:"key"`
	Value       []byte            `json:"value"`
	ContentType string            `json:"content_type"`
	Version     int64             `json:"version"`
	Labels      map[string]string `json:"labels,omitempty"`
	Checksum    string            `json:"checksum"`
	ModifiedBy  string            `json:"modified_by"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// encodeConfigItem serializes a config item to JSON bytes.
func encodeConfigItem(item *config.Item) ([]byte, error) {
	enc := &encodedItem{
		ID:          item.ID,
		Namespace:   item.Namespace,
		Key:         item.Key,
		Value:       item.Value,
		ContentType: item.ContentType,
		Version:     item.Version,
		Labels:      item.Labels,
		Checksum:    item.Checksum,
		ModifiedBy:  item.ModifiedBy,
		CreatedAt:   item.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt:   item.UpdatedAt.Format(time.RFC3339Nano),
		Metadata:    item.Metadata,
	}

	data, err := json.Marshal(enc)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal config item: %w", err)
	}

	return data, nil
}

// decodeConfigItem deserializes JSON bytes into a config item.
func decodeConfigItem(data []byte) (*config.Item, error) {
	var enc encodedItem
	if err := json.Unmarshal(data, &enc); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config item: %w", err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, enc.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}

	updatedAt, err := time.Parse(time.RFC3339Nano, enc.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse updated_at: %w", err)
	}

	return &config.Item{
		ID:          enc.ID,
		Namespace:   enc.Namespace,
		Key:         enc.Key,
		Value:       enc.Value,
		ContentType: enc.ContentType,
		Version:     enc.Version,
		Labels:      enc.Labels,
		Checksum:    enc.Checksum,
		ModifiedBy:  enc.ModifiedBy,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
		Metadata:    enc.Metadata,
	}, nil
}
