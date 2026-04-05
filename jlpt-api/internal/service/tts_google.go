package service

import (
	"context"
	"fmt"
)

type GoogleTTSProvider struct {
	// Add Google Cloud client here
}

func NewGoogleTTSProvider() (*GoogleTTSProvider, error) {
	return nil, fmt.Errorf("Google TTS not yet implemented")
}

func (g *GoogleTTSProvider) AvailableVoices() []Voice {
	return []Voice{
		{ID: "ja-JP-Neural2-B", Name: "Japanese Female 1", Gender: "female", Age: "adult"},
		{ID: "ja-JP-Wavenet-D", Name: "Japanese Male 1", Gender: "male", Age: "adult"},
	}
}

func (g *GoogleTTSProvider) Synthesize(ctx context.Context, req TTSRequest) (*TTSResult, error) {
	return nil, fmt.Errorf("Google TTS not yet implemented")
}
