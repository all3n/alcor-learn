package language_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/language"
)

func newTestService(t *testing.T) language.Service {
	t.Helper()
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())
	return language.NewService(language.NewRepository(db), database.NewTransactor(db))
}

func TestEnglishAndRussianTemplatesAndMetrics(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)
	userID := uint64(42)

	// 1. Apply English Adult template
	enSum, err := svc.ApplyTemplate(ctx, userID, "en_adult")
	require.NoError(t, err)
	assert.Equal(t, "en", enSum.Profile.LanguageCode)
	assert.Equal(t, 4500, enSum.Profile.BaseVocabSize)
	assert.Equal(t, 6, enSum.Metrics.TrackedVocabTotal)
	assert.Equal(t, 4, enSum.Metrics.MasteredVocabCount)
	assert.Equal(t, 4504, enSum.Metrics.EffectiveVocabSize)
	assert.Equal(t, 4, enSum.Metrics.GrammarTotal)
	assert.Greater(t, enSum.Metrics.AvgGrammarScore, 70.0)

	// 2. Apply Russian Foundation template
	ruSum, err := svc.ApplyTemplate(ctx, userID, "ru_foundation")
	require.NoError(t, err)
	assert.Equal(t, "ru", ruSum.Profile.LanguageCode)
	assert.Equal(t, 7, ruSum.Metrics.TrackedVocabTotal)
	assert.Equal(t, 7, ruSum.Metrics.GrammarTotal)

	// 3. Add a new Russian word and review it until mastered
	vocab, err := svc.CreateVocab(ctx, userID, language.VocabInput{
		LanguageCode: "ru",
		Term:         "математика",
		Phonetic:     "матема́тика",
		PartOfSpeech: "сущ. (ж.р.)",
		Meaning:      "数学",
		Example:      "Математика — царица наук.",
		Topic:        "学科",
	})
	require.NoError(t, err)
	assert.Equal(t, language.StatusNew, vocab.Status)

	// Review "known" twice to reach mastered status
	reviewed, err := svc.ReviewVocab(ctx, userID, vocab.ID, language.ReviewVocabInput{Outcome: language.OutcomeKnown})
	require.NoError(t, err)
	assert.Equal(t, language.StatusFamiliar, reviewed.Status)

	reviewed, err = svc.ReviewVocab(ctx, userID, vocab.ID, language.ReviewVocabInput{Outcome: language.OutcomeKnown})
	require.NoError(t, err)
	assert.Equal(t, language.StatusMastered, reviewed.Status)

	// 4. Add a new Russian grammar topic and update its mastery score
	score90 := 90.0
	gram, err := svc.CreateGrammar(ctx, userID, language.GrammarInput{
		LanguageCode: "ru",
		Category:     "句法结构",
		Title:        "котрый 引导的限定从句",
		Summary:      "который 的性数与先行词一致，格由其在从句中的句法成分决定",
		Difficulty:   4,
		MasteryScore: &score90,
	})
	require.NoError(t, err)
	assert.Equal(t, 90.0, gram.MasteryScore)

	// 5. Verify overview reflects updated Russian vocabulary and grammar metrics
	overview, err := svc.Overview(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, overview, 2)
}
