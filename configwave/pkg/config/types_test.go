package config

import (
	"testing"
	"time"
)

func TestItem_FullKey(t *testing.T) {
	item := &Item{Namespace: "proxy", Key: "upstream/backend-1"}
	got := item.FullKey()
	want := "proxy/upstream/backend-1"
	if got != want {
		t.Errorf("FullKey() = %q, want %q", got, want)
	}
}

func TestItem_ComputeChecksum(t *testing.T) {
	item := &Item{Value: []byte(`{"host":"10.0.0.1","port":8080}`)}
	checksum := item.ComputeChecksum()
	if checksum == "" {
		t.Error("ComputeChecksum() returned empty string")
	}
	// Same value should produce the same checksum
	if checksum != item.ComputeChecksum() {
		t.Error("ComputeChecksum() is not deterministic")
	}
}

func TestItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		item    *Item
		wantErr bool
	}{
		{
			name: "valid item",
			item: &Item{
				Namespace: "proxy",
				Key:       "upstream/backend-1",
				Value:     []byte(`{"host":"10.0.0.1"}`),
				Labels:    map[string]string{"region": "us-east"},
			},
			wantErr: false,
		},
		{
			name: "missing namespace",
			item: &Item{
				Key:   "upstream/backend-1",
				Value: []byte(`{}`),
			},
			wantErr: true,
		},
		{
			name: "missing key",
			item: &Item{
				Namespace: "proxy",
				Value:     []byte(`{}`),
			},
			wantErr: true,
		},
		{
			name: "missing value",
			item: &Item{
				Namespace: "proxy",
				Key:       "upstream/backend-1",
			},
			wantErr: true,
		},
		{
			name: "invalid namespace - starts with number",
			item: &Item{
				Namespace: "1proxy",
				Key:       "upstream/backend-1",
				Value:     []byte(`{}`),
			},
			wantErr: true,
		},
		{
			name: "value too large",
			item: &Item{
				Namespace: "proxy",
				Key:       "upstream/backend-1",
				Value:     make([]byte, MaxValueSize+1),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.item.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestItem_Clone(t *testing.T) {
	original := &Item{
		ID:          "test-id",
		Namespace:   "proxy",
		Key:         "upstream/backend-1",
		Value:       []byte(`{"host":"10.0.0.1"}`),
		ContentType: "application/json",
		Version:     3,
		Labels:      map[string]string{"region": "us-east"},
		Metadata:    map[string]string{"source": "api"},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	clone := original.Clone()

	// Verify values are equal
	if clone.ID != original.ID {
		t.Errorf("clone ID = %q, want %q", clone.ID, original.ID)
	}
	if clone.FullKey() != original.FullKey() {
		t.Errorf("clone FullKey() = %q, want %q", clone.FullKey(), original.FullKey())
	}

	// Verify deep copy — mutating clone should not affect original
	clone.Labels["region"] = "us-west"
	if original.Labels["region"] != "us-east" {
		t.Error("Clone() did not deep copy labels — original was mutated")
	}

	clone.Value[0] = 'X'
	if original.Value[0] != '{' {
		t.Error("Clone() did not deep copy value — original was mutated")
	}
}

func TestFilter_MatchesItem(t *testing.T) {
	item := &Item{
		Namespace: "proxy",
		Key:       "upstream/backend-1",
		Labels: map[string]string{
			"region": "us-east",
			"role":   "proxy",
		},
	}

	tests := []struct {
		name   string
		filter *Filter
		want   bool
	}{
		{
			name:   "empty filter matches everything",
			filter: &Filter{},
			want:   true,
		},
		{
			name:   "matching namespace",
			filter: &Filter{Namespace: "proxy"},
			want:   true,
		},
		{
			name:   "non-matching namespace",
			filter: &Filter{Namespace: "cache"},
			want:   false,
		},
		{
			name:   "matching key prefix",
			filter: &Filter{KeyPrefix: "upstream/"},
			want:   true,
		},
		{
			name:   "non-matching key prefix",
			filter: &Filter{KeyPrefix: "downstream/"},
			want:   false,
		},
		{
			name: "matching labels",
			filter: &Filter{Labels: map[string]string{
				"region": "us-east",
			}},
			want: true,
		},
		{
			name: "non-matching labels",
			filter: &Filter{Labels: map[string]string{
				"region": "eu-west",
			}},
			want: false,
		},
		{
			name: "partial label match (AND logic)",
			filter: &Filter{Labels: map[string]string{
				"region": "us-east",
				"env":    "prod",
			}},
			want: false, // "env" label doesn't exist on item
		},
		{
			name: "combined namespace + labels",
			filter: &Filter{
				Namespace: "proxy",
				Labels:    map[string]string{"role": "proxy"},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.filter.MatchesItem(item)
			if got != tt.want {
				t.Errorf("MatchesItem() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEventType_String(t *testing.T) {
	tests := []struct {
		et   EventType
		want string
	}{
		{EventTypeCreated, "CREATED"},
		{EventTypeUpdated, "UPDATED"},
		{EventTypeDeleted, "DELETED"},
		{EventType(99), "UNKNOWN"},
	}
	for _, tt := range tests {
		if got := tt.et.String(); got != tt.want {
			t.Errorf("EventType(%d).String() = %q, want %q", tt.et, got, tt.want)
		}
	}
}
