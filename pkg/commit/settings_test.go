package commit

import (
	"slices"
	"testing"
)

func TestNormalizeProviders(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		requested []string
		want      []string
		wantErr   bool
	}{
		{
			name:      "names are trimmed and lowercased",
			requested: []string{" OpenAI ", "local"},
			want:      []string{"openai", "local"},
		},
		{
			name:      "several models of one provider",
			requested: []string{"gemini:model-a", "Gemini: model-b", "gemini"},
			want:      []string{"gemini:model-a", "gemini:model-b", "gemini"},
		},
		{
			name:      "model keeps its case and later colons",
			requested: []string{"OPENAI:Org/Qwen3:8B"},
			want:      []string{"openai:Org/Qwen3:8B"},
		},
		{
			name:      "comma-separated environment values",
			requested: []string{"claude,gemini:model-a,", "openai"},
			want:      []string{"claude", "gemini:model-a", "openai"},
		},
		{
			name:      "no providers",
			requested: nil,
			want:      []string{},
		},
		{
			name:      "empty model",
			requested: []string{"gemini:"},
			wantErr:   true,
		},
		{
			name:      "empty provider",
			requested: []string{":model-a"},
			wantErr:   true,
		},
		{
			name:      "local model",
			requested: []string{"local:model.gguf"},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := normalizeProviders(tt.requested)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalizeProviders() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("normalizeProviders() = %q, want %q", got, tt.want)
			}
		})
	}
}
