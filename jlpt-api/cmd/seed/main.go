// cmd/seed/main.go
package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// GrammarPoint represents a JLPT grammar point from CSV
type GrammarPoint struct {
	JlptLevel   int
	Pattern     string
	MeaningEN   string
	Explanation string
	ExampleJP   string
	ExampleEN   string
	Notes       string
}

func main() {
	var (
		grammarFile = flag.String("grammar", "", "Path to grammar CSV file")
		levelsStr   = flag.String("levels", "5", "Comma-separated JLPT levels to seed (e.g., 5,4,3)")
		dbURL       = flag.String("db-url", "", "Database URL")
	)
	flag.Parse()

	if *dbURL == "" {
		*dbURL = os.Getenv("DATABASE_URL")
	}
	if *dbURL == "" {
		fmt.Println("Error: Database URL required (use -db-url flag or DATABASE_URL env)")
		os.Exit(1)
	}

	// Parse levels
	levelStrs := strings.Split(*levelsStr, ",")
	var levels []int
	for _, s := range levelStrs {
		level, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			fmt.Printf("Error: Invalid level: %s\n", s)
			os.Exit(1)
		}
		levels = append(levels, level)
	}

	ctx := context.Background()

	// Connect to database
	pool, err := pgxpool.New(ctx, *dbURL)
	if err != nil {
		fmt.Printf("Error connecting to database: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Seed grammar points if file provided
	if *grammarFile != "" {
		if err := seedGrammar(ctx, pool, *grammarFile, levels); err != nil {
			fmt.Printf("Error seeding grammar: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Println("Seeding completed successfully!")
}

func seedGrammar(ctx context.Context, pool *pgxpool.Pool, filePath string, targetLevels []int) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("opening grammar file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header
	_, err = reader.Read()
	if err != nil {
		return fmt.Errorf("reading header: %w", err)
	}

	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("reading CSV: %w", err)
	}

	// Create a map for quick level lookup
	levelMap := make(map[int]bool)
	for _, level := range targetLevels {
		levelMap[level] = true
	}

	var seededCount int
	for _, record := range records {
		if len(record) < 7 {
			continue
		}

		level, err := strconv.Atoi(record[0])
		if err != nil {
			fmt.Printf("Warning: Invalid level in record: %s\n", record[0])
			continue
		}

		// Check if this level should be seeded
		if !levelMap[level] {
			continue
		}

		point := GrammarPoint{
			JlptLevel:   level,
			Pattern:     record[1],
			MeaningEN:   record[2],
			Explanation: record[3],
			ExampleJP:   record[4],
			ExampleEN:   record[5],
			Notes:       record[6],
		}

		if err := insertGrammarPoint(ctx, pool, point); err != nil {
			fmt.Printf("Warning: Failed to insert grammar point %s: %v\n", point.Pattern, err)
			continue
		}
		seededCount++
	}

	fmt.Printf("Seeded %d grammar points for levels %v\n", seededCount, targetLevels)
	return nil
}

func insertGrammarPoint(ctx context.Context, pool *pgxpool.Pool, point GrammarPoint) error {
	query := `
		INSERT INTO grammar_points (jlpt_level, pattern, meaning_en, explanation, example_jp, example_en, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (pattern) DO UPDATE SET
			jlpt_level = EXCLUDED.jlpt_level,
			meaning_en = EXCLUDED.meaning_en,
			explanation = EXCLUDED.explanation,
			example_jp = EXCLUDED.example_jp,
			example_en = EXCLUDED.example_en,
			notes = EXCLUDED.notes
	`

	_, err := pool.Exec(ctx, query,
		point.JlptLevel,
		point.Pattern,
		point.MeaningEN,
		point.Explanation,
		point.ExampleJP,
		point.ExampleEN,
		point.Notes,
	)
	return err
}

// GetGrammarFilename returns the CSV filename for a given JLPT level
func GetGrammarFilename(level int) string {
	switch level {
	case 5:
		return "grammar_n5.csv"
	case 4:
		return "grammar_n4.csv"
	case 3:
		return "grammar_n3.csv"
	case 2:
		return "grammar_n2.csv"
	case 1:
		return "grammar_n1.csv"
	default:
		return ""
	}
}
