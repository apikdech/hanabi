// internal/service/audio_pipeline.go
package service

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type AudioPipeline struct {
	ttsService *TTSService
	storageDir string
}

func NewAudioPipeline(ttsService *TTSService, storageDir string) *AudioPipeline {
	return &AudioPipeline{
		ttsService: ttsService,
		storageDir: storageDir,
	}
}

type LineAudio struct {
	LineIndex int
	AudioData []byte
	Duration  time.Duration
	SpeakerID string
}

type ExerciseAudio struct {
	FullAudioURL  string
	LineAudioURLs []string
	TotalDuration time.Duration
}

func (p *AudioPipeline) GenerateExerciseAudio(
	ctx context.Context,
	exerciseID string,
	script *ListeningScript,
) (*ExerciseAudio, error) {
	// Assign voices to speakers
	speakerVoices := p.assignVoices(script.Speakers)

	// Generate audio for each line
	var lineAudios []LineAudio
	var totalDuration time.Duration

	for i, line := range script.Lines {
		voice := speakerVoices[line.Speaker]

		result, err := p.ttsService.SynthesizeLine(ctx, line.Jp, voice, 1.0)
		if err != nil {
			return nil, fmt.Errorf("failed to synthesize line %d: %w", i, err)
		}

		lineAudios = append(lineAudios, LineAudio{
			LineIndex: i,
			AudioData: result.Audio,
			Duration:  result.Duration,
			SpeakerID: line.Speaker,
		})

		totalDuration += result.Duration
		// Add pause between lines (300-500ms)
		totalDuration += 400 * time.Millisecond
	}

	// Save individual line audio files
	var lineURLs []string
	for _, la := range lineAudios {
		filename := fmt.Sprintf("%s_line_%d.wav", exerciseID, la.LineIndex)
		filepath := filepath.Join(p.storageDir, filename)

		if err := os.WriteFile(filepath, la.AudioData, 0644); err != nil {
			return nil, err
		}

		lineURLs = append(lineURLs, "/audio/"+filename)
	}

	// Stitch audio with pauses (simplified - in production use audio library)
	fullAudio := p.stitchAudio(lineAudios)
	fullFilename := fmt.Sprintf("%s_full.wav", exerciseID)
	fullFilepath := filepath.Join(p.storageDir, fullFilename)

	if err := os.WriteFile(fullFilepath, fullAudio, 0644); err != nil {
		return nil, err
	}

	return &ExerciseAudio{
		FullAudioURL:  "/audio/" + fullFilename,
		LineAudioURLs: lineURLs,
		TotalDuration: totalDuration,
	}, nil
}

func (p *AudioPipeline) assignVoices(speakers []Speaker) map[string]string {
	// Simple voice assignment based on gender
	voiceMap := make(map[string]string)
	voiceIndex := map[string]int{"female": 0, "male": 0}

	femaleVoices := []string{"female_young", "female_adult"}
	maleVoices := []string{"male_young", "male_adult"}

	for _, speaker := range speakers {
		if speaker.Gender == "female" {
			voiceMap[speaker.ID] = femaleVoices[voiceIndex["female"]%len(femaleVoices)]
			voiceIndex["female"]++
		} else {
			voiceMap[speaker.ID] = maleVoices[voiceIndex["male"]%len(maleVoices)]
			voiceIndex["male"]++
		}
	}

	return voiceMap
}

func (p *AudioPipeline) stitchAudio(lineAudios []LineAudio) []byte {
	// Simplified: just concatenate
	// In production, use proper audio stitching with silence gaps
	var buf bytes.Buffer
	for _, la := range lineAudios {
		buf.Write(la.AudioData)
		// Add silence placeholder (real implementation needs proper audio library)
	}
	return buf.Bytes()
}
