package main

import (
	"compress/gzip"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/jlpt-pwa/jlpt-api/pkg/jmdict"
)

func main() {
	var (
		jmdictFile  = flag.String("jmdict", "", "Path to JMdict_e.gz")
		grammarFile = flag.String("grammar", "", "Path to grammar_points.csv")
		dbURL       = flag.String("db-url", "", "Database URL")
	)
	flag.Parse()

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
		if err := seedGrammar(ctx, queries, *grammarFile); err != nil {
			log.Fatalf("grammar seed failed: %v", err)
		}
	}

	fmt.Println("seed completed")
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

	fmt.Printf("seeded %d N5 words\n", count)
	return nil
}

func seedGrammar(ctx context.Context, queries *db.Queries, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) < 7 {
			continue
		}

		level := 5
		_, err := queries.CreateGrammarPoint(ctx, db.CreateGrammarPointParams{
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
	}

	fmt.Println("seeded N5 grammar points")
	return nil
}
