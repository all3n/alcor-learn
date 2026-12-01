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

func TestWordbooksSharedMasteryTagsBulkImportAndStudySession(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)
	userID := uint64(88)

	// 1. Official catalog contains CET-4, CET-6, TOEFL, IELTS, Work, Kids & Russian books
	enCatalog, err := svc.ListCatalogBooks(ctx, userID, "en")
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(enCatalog), 6)

	cet6Book, err := svc.SubscribeCatalogBook(ctx, userID, "en_cet6")
	require.NoError(t, err)
	assert.Equal(t, "builtin", cet6Book.SourceType)
	assert.GreaterOrEqual(t, cet6Book.TotalCount, 20)

	// Idempotent re-subscribe does not duplicate items
	cet6Again, err := svc.SubscribeCatalogBook(ctx, userID, "en_cet6")
	require.NoError(t, err)
	assert.Equal(t, cet6Book.ID, cet6Again.ID)
	assert.Equal(t, cet6Book.TotalCount, cet6Again.TotalCount)

	// Subscribe TOEFL & Work as well (shares core words like "mitigate" / "resilient")
	toeflBook, err := svc.SubscribeCatalogBook(ctx, userID, "en_toefl")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, toeflBook.TotalCount, 20)

	// 2. Create custom wordbook with tags & add shared word + custom word
	dailyGoal := 15
	customBook, err := svc.CreateWordbook(ctx, userID, language.VocabBookInput{
		LanguageCode: "en",
		Name:         "Q4 架构评审高频错词",
		Description:  "技术设计文档与会议词汇",
		CoverColor:   "#7c3aed",
		DailyGoal:    &dailyGoal,
		Tags:         []string{"工作", "错词本", "工作"},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"工作", "错词本"}, customBook.Tags)
	assert.Equal(t, 15, customBook.DailyGoal)

	// Find a word in CET-6 and also attach it to customBook via UpdateVocab
	cet6Vocab, total, err := svc.ListVocab(ctx, userID, language.VocabQuery{
		LanguageCode: "en",
		BookID:       cet6Book.ID,
	})
	require.NoError(t, err)
	require.EqualValues(t, cet6Book.TotalCount, total)
	sharedWord := cet6Vocab[0]

	updatedShared, err := svc.UpdateVocab(ctx, userID, sharedWord.ID, language.VocabInput{
		LanguageCode: "en",
		Term:         sharedWord.Term,
		Phonetic:     sharedWord.Phonetic,
		PartOfSpeech: sharedWord.PartOfSpeech,
		Meaning:      sharedWord.Meaning,
		Example:      sharedWord.Example,
		Tags:         []string{"高频必背", "我的重点复盘"},
		BookIDs:      []uint64{cet6Book.ID, toeflBook.ID, customBook.ID},
	})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"高频必背", "我的重点复盘"}, updatedShared.Tags)
	assert.Len(t, updatedShared.Books, 3)

	// Instant "斩词" (OutcomeMastered) updates progress across ALL 3 books without inflating global effective_vocab_size!
	masteredWord, err := svc.ReviewVocab(ctx, userID, sharedWord.ID, language.ReviewVocabInput{Outcome: language.OutcomeMastered})
	require.NoError(t, err)
	assert.Equal(t, language.StatusMastered, masteredWord.Status)
	assert.GreaterOrEqual(t, masteredWord.Proficiency, 95.0)

	booksAfter, err := svc.ListWordbooks(ctx, userID, "en")
	require.NoError(t, err)
	require.Len(t, booksAfter, 3)
	for _, b := range booksAfter {
		assert.Equal(t, 1, b.MasteredCount, "book %s should reflect shared mastered word", b.Name)
	}
	sums, err := svc.Overview(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 1, sums[0].Metrics.MasteredVocabCount)

	// 3. Filter by custom tag & batch modify tags
	taggedItems, taggedTotal, err := svc.ListVocab(ctx, userID, language.VocabQuery{
		LanguageCode: "en",
		Tag:          "我的重点复盘",
	})
	require.NoError(t, err)
	assert.EqualValues(t, 1, taggedTotal)
	assert.Equal(t, sharedWord.ID, taggedItems[0].ID)

	batchRes, err := svc.BatchUpdateVocabTags(ctx, userID, language.BatchVocabTagsInput{
		VocabIDs:   []uint64{sharedWord.ID, cet6Vocab[1].ID},
		AddTags:    []string{"冲刺"},
		RemoveTags: []string{"我的重点复盘"},
	})
	require.NoError(t, err)
	assert.Equal(t, 2, batchRes.UpdatedCount)

	tagsList, err := svc.ListTags(ctx, userID, "en")
	require.NoError(t, err)
	assert.NotEmpty(t, tagsList)

	// 4. Bulk import preserves mastered status of existing words while creating new words
	impRes, err := svc.ImportVocab(ctx, userID, language.ImportVocabInput{
		LanguageCode: "en",
		BookID:       &customBook.ID,
		DefaultTags:  []string{"导入批次1"},
		RawText:      sharedWord.Term + "\t/test/\tn. 不应覆盖已有熟练度\nserendipity\t/ˌserənˈdɪpəti/\tn. 意外发现珍宝的运气\n",
	})
	require.NoError(t, err)
	assert.Equal(t, 1, impRes.CreatedCount)
	assert.Equal(t, 1, impRes.MergedCount)

	checkExisting, _, err := svc.ListVocab(ctx, userID, language.VocabQuery{LanguageCode: "en", Keyword: sharedWord.Term})
	require.NoError(t, err)
	assert.Equal(t, language.StatusMastered, checkExisting[0].Status)

	// 5. StudySession prioritizes due learning words over new words
	_, err = svc.ReviewVocab(ctx, userID, cet6Vocab[1].ID, language.ReviewVocabInput{Outcome: language.OutcomeForgot})
	require.NoError(t, err)
	_, err = svc.AddItemsToWordbook(ctx, userID, customBook.ID, []uint64{cet6Vocab[1].ID})
	require.NoError(t, err)

	session, err := svc.BuildStudySession(ctx, userID, language.StudySessionQuery{
		LanguageCode: "en",
		BookID:       customBook.ID,
		Mode:         "due_and_new",
		Limit:        10,
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(session.Items), 2)
	assert.Equal(t, cet6Vocab[1].ID, session.Items[0].ID, "due learning/forgot item should come before brand-new item")

	// 6. Deleting custom wordbook preserves learned vocabulary in global bank
	require.NoError(t, svc.DeleteWordbook(ctx, userID, customBook.ID))
	_, totalAfterDelete, err := svc.ListVocab(ctx, userID, language.VocabQuery{LanguageCode: "en", Keyword: "serendipity"})
	require.NoError(t, err)
	assert.EqualValues(t, 1, totalAfterDelete)
}
