package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type VoicevoxProvider struct {
	baseURL string
	client  *http.Client
}

func NewVoicevoxProvider(baseURL string) (*VoicevoxProvider, error) {
	return &VoicevoxProvider{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (v *VoicevoxProvider) AvailableVoices() []Voice {
	// VOICEVOX speaker list - hardcoded for now
	return []Voice{
		{ID: "3", Name: "ずんだもん", Gender: "female", Age: "young_adult"},
		{ID: "1", Name: "四国めたん", Gender: "female", Age: "adult"},
		{ID: "13", Name: "青山龍星", Gender: "male", Age: "young_adult"},
		{ID: "2", Name: "玄野武宏", Gender: "male", Age: "adult"},
	}
}

func (v *VoicevoxProvider) Synthesize(ctx context.Context, req TTSRequest) (*TTSResult, error) {
	// 1. Get audio query
	queryURL := fmt.Sprintf("%s/audio_query?text=%s&speaker=%s",
		v.baseURL, url.QueryEscape(req.Text), req.VoiceID)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", queryURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create audio_query request: %w", err)
	}
	queryResp, err := v.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("audio_query failed: %w", err)
	}
	defer queryResp.Body.Close()

	if queryResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("audio_query returned %d", queryResp.StatusCode)
	}

	var queryData map[string]interface{}
	if err := json.NewDecoder(queryResp.Body).Decode(&queryData); err != nil {
		return nil, err
	}

	// Adjust speed if needed
	if req.Speed != 1.0 {
		queryData["speedScale"] = req.Speed
	}

	// 2. Synthesize
	synthBody, _ := json.Marshal(queryData)
	synthURL := fmt.Sprintf("%s/synthesis?speaker=%s", v.baseURL, req.VoiceID)

	synthReq, err := http.NewRequestWithContext(ctx, "POST", synthURL, bytes.NewReader(synthBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create synthesis request: %w", err)
	}
	synthReq.Header.Set("Content-Type", "application/json")

	synthResp, err := v.client.Do(synthReq)
	if err != nil {
		return nil, fmt.Errorf("synthesis failed: %w", err)
	}
	defer synthResp.Body.Close()

	if synthResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("synthesis returned %d", synthResp.StatusCode)
	}

	audio, err := io.ReadAll(synthResp.Body)
	if err != nil {
		return nil, err
	}

	// Estimate duration (rough: ~5 chars per second at normal speed)
	duration := time.Duration(float64(len([]rune(req.Text)))*200) * time.Millisecond
	duration = time.Duration(float64(duration) / req.Speed)

	return &TTSResult{
		Audio:    audio,
		Duration: duration,
		Format:   "wav",
	}, nil
}
