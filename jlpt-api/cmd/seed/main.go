package main

import (
	"compress/gzip"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/jlpt-pwa/jlpt-api/pkg/jmdict"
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
		jmdictFile  = flag.String("jmdict", "", "Path to JMdict_e.gz")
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

	dbpool, err := pgxpool.New(ctx, *dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer dbpool.Close()

	queries := db.New(dbpool)

	if *jmdictFile != "" {
		if err := seedJmdict(ctx, queries, *jmdictFile); err != nil {
			log.Fatalf("jmdict seed failed: %v", err)
		}
	}

	if *grammarFile != "" {
		if err := seedGrammar(ctx, queries, *grammarFile, levels); err != nil {
			log.Fatalf("grammar seed failed: %v", err)
		}
	}

	fmt.Println("Seed completed successfully!")
}

func seedJmdict(ctx context.Context, queries *db.Queries, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	dict, err := jmdict.Parse(gz)
	if err != nil {
		return err
	}

	count := 0
	for _, entry := range dict.Entries {
		level := entry.GetJlptLevel()
		if level != 5 {
			continue
		}

		_, err := queries.CreateWord(ctx, db.CreateWordParams{
			JlptLevel: int16(level),
			Kanji:     pgtype.Text{String: entry.GetKanji(), Valid: entry.GetKanji() != ""},
			Reading:   entry.GetReading(),
			Meaning:   entry.GetMeanings(),
			Pos:       entry.GetPos(),
		})
		if err != nil {
			log.Printf("failed to insert word %s: %v", entry.GetKanji(), err)
			continue
		}
		count++
	}

	fmt.Printf("Seeded %d N5 words\n", count)
	return nil
}

func seedGrammar(ctx context.Context, queries *db.Queries, filePath string, targetLevels []int) error {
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

		_, err = queries.CreateGrammarPoint(ctx, db.CreateGrammarPointParams{
			JlptLevel:   int16(level),
			Pattern:     record[1],
			MeaningEn:   record[2],
			Explanation: record[3],
			ExampleJp:   record[4],
			ExampleEn:   record[5],
			Notes:       pgtype.Text{String: record[6], Valid: record[6] != ""},
		})
		if err != nil {
			log.Printf("failed to insert grammar %s: %v", record[1], err)
			continue
		}
		seededCount++
	}

	fmt.Printf("Seeded %d grammar points for levels %v\n", seededCount, targetLevels)
	return nil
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
