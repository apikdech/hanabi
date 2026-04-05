package service

import (
	"context"
	"fmt"
	"time"
)

type TTSProvider interface {
	Synthesize(ctx context.Context, req TTSRequest) (*TTSResult, error)
	AvailableVoices() []Voice
}

type TTSRequest struct {
	Text    string
	VoiceID string
	Speed   float64 // 0.5 - 2.0
	Format  string  // "mp3" | "wav" | "ogg"
}

type TTSResult struct {
	Audio    []byte
	Duration time.Duration
	Format   string
}

type Voice struct {
	ID     string
	Name   string
	Gender string // "male" | "female"
	Age    string // "child" | "young_adult" | "adult" | "elderly"
	Style  string // "normal" | "cheerful" | "serious"
}

var voiceProfiles = map[string]map[string]string{
	"voicevox": {
		"female_young": "3",  // ずんだもん
		"female_adult": "1",  // 四国めたん
		"male_young":   "13", // 青山龍星
		"male_adult":   "2",  // 玄野武宏
	},
}

type TTSService struct {
	provider TTSProvider
}

func NewTTSService(providerType string, baseURL string) (*TTSService, error) {
	var provider TTSProvider
	var err error

	switch providerType {
	case "voicevox":
		provider, err = NewVoicevoxProvider(baseURL)
	case "google":
		provider, err = NewGoogleTTSProvider()
	default:
		return nil, fmt.Errorf("unknown TTS provider: %s", providerType)
	}

	if err != nil {
		return nil, err
	}

	return &TTSService{
		provider: provider,
	}, nil
}

func (s *TTSService) SynthesizeLine(ctx context.Context, text, voiceProfile string, speed float64) (*TTSResult, error) {
	voices := s.provider.AvailableVoices()
	var selectedVoice Voice

	// Map profile to voice
	for _, v := range voices {
		if matchesProfile(v, voiceProfile) {
			selectedVoice = v
			break
		}
	}

	if selectedVoice.ID == "" {
		return nil, fmt.Errorf("no voice found for profile: %s", voiceProfile)
	}

	return s.provider.Synthesize(ctx, TTSRequest{
		Text:    text,
		VoiceID: selectedVoice.ID,
		Speed:   speed,
		Format:  "mp3",
	})
}

func matchesProfile(voice Voice, profile string) bool {
	// Simple matching logic
	return voice.Gender == profile || voice.Age == profile
}
