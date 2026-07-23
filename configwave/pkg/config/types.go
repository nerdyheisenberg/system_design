// Package config provides core configuration types and validation utilities
// for the ConfigWave distributed config distribution system.
//
// These types are the public API surface — used by the Go SDK, CLI, and
// internal components alike. They are deliberately kept independent of
// Protobuf-generated types so external consumers don't need protobuf deps.
package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Item represents a configuration entry in ConfigWave.
// This is the core domain type — all operations revolve around it.
type Item struct {
	// ID is a unique identifier (auto-generated UUID if not provided).
	ID string `json:"id"`

	// Namespace provides logical grouping (e.g., "proxy", "cache", "loadbalancer").
	Namespace string `json:"namespace"`

	// Key is the config key within the namespace (e.g., "upstream/backend-pool-1").
	Key string `json:"key"`

	// Value is the raw config value (can be JSON, YAML, TOML, or plain text).
	Value []byte `json:"value"`

	// ContentType describes the format of Value (e.g., "application/json").
	ContentType string `json:"content_type"`

	// Version is a monotonically increasing version number for this key.
	Version int64 `json:"version"`

	// Labels are key-value pairs used for targeting and filtering.
	// The distribution engine uses labels to determine which agents receive this config.
	Labels map[string]string `json:"labels"`

	// Checksum is the SHA-256 hash of Value for integrity verification.
	Checksum string `json:"checksum"`

	// ModifiedBy records who created or last modified this config.
	ModifiedBy string `json:"modified_by"`

	// CreatedAt is when this config was first created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when this config was last modified.
	UpdatedAt time.Time `json:"updated_at"`

	// Metadata is an extensible bag of key-value pairs for additional info.
	Metadata map[string]string `json:"metadata,omitempty"`
}

// FullKey returns the fully qualified key "namespace/key".
func (i *Item) FullKey() string {
	return i.Namespace + "/" + i.Key
}

// ComputeChecksum calculates and returns the SHA-256 hash of the Value.
func (i *Item) ComputeChecksum() string {
	h := sha256.Sum256(i.Value)
	return hex.EncodeToString(h[:])
}

// UpdateChecksum recalculates and sets the Checksum field.
func (i *Item) UpdateChecksum() {
	i.Checksum = i.ComputeChecksum()
}

// Validate performs basic validation on the config item.
func (i *Item) Validate() error {
	if i.Namespace == "" {
		return fmt.Errorf("namespace is required")
	}
	if i.Key == "" {
		return fmt.Errorf("key is required")
	}
	if err := ValidateNamespace(i.Namespace); err != nil {
		return fmt.Errorf("invalid namespace: %w", err)
	}
	if err := ValidateKey(i.Key); err != nil {
		return fmt.Errorf("invalid key: %w", err)
	}
	if len(i.Value) == 0 {
		return fmt.Errorf("value is required")
	}
	if len(i.Value) > MaxValueSize {
		return fmt.Errorf("value exceeds maximum size of %d bytes", MaxValueSize)
	}
	if len(i.Labels) > MaxLabels {
		return fmt.Errorf("too many labels (max %d)", MaxLabels)
	}
	for k, v := range i.Labels {
		if err := ValidateLabelKey(k); err != nil {
			return fmt.Errorf("invalid label key %q: %w", k, err)
		}
		if err := ValidateLabelValue(v); err != nil {
			return fmt.Errorf("invalid label value %q for key %q: %w", v, k, err)
		}
	}
	return nil
}

// Clone returns a deep copy of the config item.
func (i *Item) Clone() *Item {
	clone := *i

	// Deep copy the byte slice
	if i.Value != nil {
		clone.Value = make([]byte, len(i.Value))
		copy(clone.Value, i.Value)
	}

	// Deep copy maps
	if i.Labels != nil {
		clone.Labels = make(map[string]string, len(i.Labels))
		for k, v := range i.Labels {
			clone.Labels[k] = v
		}
	}
	if i.Metadata != nil {
		clone.Metadata = make(map[string]string, len(i.Metadata))
		for k, v := range i.Metadata {
			clone.Metadata[k] = v
		}
	}

	return &clone
}

// EventType represents the type of config change event.
type EventType int

const (
	EventTypeCreated EventType = iota + 1
	EventTypeUpdated
	EventTypeDeleted
)

// String returns a human-readable event type.
func (e EventType) String() string {
	switch e {
	case EventTypeCreated:
		return "CREATED"
	case EventTypeUpdated:
		return "UPDATED"
	case EventTypeDeleted:
		return "DELETED"
	default:
		return "UNKNOWN"
	}
}

// WatchEvent represents a config change notification.
type WatchEvent struct {
	Type         EventType `json:"type"`
	Item         *Item     `json:"item"`
	PreviousItem *Item     `json:"previous_item,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
}

// Filter defines criteria for listing/searching config items.
type Filter struct {
	Namespace string            `json:"namespace,omitempty"`
	KeyPrefix string            `json:"key_prefix,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
	Limit     int               `json:"limit,omitempty"`
	PageToken string            `json:"page_token,omitempty"`
}

// MatchesItem returns true if the item matches this filter's criteria.
func (f *Filter) MatchesItem(item *Item) bool {
	if f.Namespace != "" && item.Namespace != f.Namespace {
		return false
	}
	if f.KeyPrefix != "" && !strings.HasPrefix(item.Key, f.KeyPrefix) {
		return false
	}
	// Labels use AND logic — all filter labels must be present on the item.
	for k, v := range f.Labels {
		if itemVal, ok := item.Labels[k]; !ok || itemVal != v {
			return false
		}
	}
	return true
}

// Constants for validation limits.
const (
	MaxValueSize     = 1 << 20  // 1 MiB
	MaxLabels        = 64
	MaxKeyLength     = 256
	MaxNamespaceLen  = 64
	MaxLabelKeyLen   = 128
	MaxLabelValueLen = 256
)

// Validation regexes — allowing alphanumeric, hyphens, underscores, dots, and slashes.
var (
	namespaceRegex  = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)
	keyRegex        = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./-]{0,255}$`)
	labelKeyRegex   = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_./-]{0,127}$`)
	labelValueRegex = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./ -]{0,255}$`)
)

// ValidateNamespace checks if a namespace string is valid.
func ValidateNamespace(ns string) error {
	if !namespaceRegex.MatchString(ns) {
		return fmt.Errorf("namespace must match %s", namespaceRegex.String())
	}
	return nil
}

// ValidateKey checks if a key string is valid.
func ValidateKey(key string) error {
	if !keyRegex.MatchString(key) {
		return fmt.Errorf("key must match %s", keyRegex.String())
	}
	return nil
}

// ValidateLabelKey checks if a label key is valid.
func ValidateLabelKey(key string) error {
	if !labelKeyRegex.MatchString(key) {
		return fmt.Errorf("label key must match %s", labelKeyRegex.String())
	}
	return nil
}

// ValidateLabelValue checks if a label value is valid.
func ValidateLabelValue(val string) error {
	if !labelValueRegex.MatchString(val) {
		return fmt.Errorf("label value must match %s", labelValueRegex.String())
	}
	return nil
}
