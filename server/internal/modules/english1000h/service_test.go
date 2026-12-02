package english1000h_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/english1000h"
)

type stubLLM struct {
	response string
}

func (s stubLLM) CompleteJSON(_ context.Context, _ config.LLMProviderConfig, _, _ string, _ any) (string, error) {
	return s.response, nil
}

type stubLearning struct {
	logs []string
}

func (l *stubLearning) CreateStudyLog(_ context.Context, _ uint64, logType, title string, durationMinutes int, _, _ string) (uint64, error) {
	l.logs = append(l.logs, logType+":"+title)
	return uint64(len(l.logs)), nil
}

type stubVocab struct {
	added []english1000h.QuickAddVocabInput
}

func (v *stubVocab) QuickAddEnglishVocab(_ context.Context, _ uint64, in english1000h.QuickAddVocabInput) (any, error) {
	v.added = append(v.added, in)
	return map[string]any{"term": in.Term, "tags": in.Tags}, nil
}

func TestServiceLifecycleOverviewRewriteCheckinAndQuickAdd(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())

	vendorDir := t.TempDir()
	repoRoot := filepath.Join(vendorDir, filepath.FromSlash(english1000h.VendorRepo))
	lessonPath := "1000-hours/sounds-of-american-english/0-intro.md"
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, "1000-hours/sounds-of-american-english"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, "book"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, filepath.FromSlash(lessonPath)), []byte("# 语音塑造\n内容 <span class=\"pho\">ə</span>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, "book/chapter1.md"), []byte("# 第一章 起点\n内容"), 0o644))

	cfg := &config.Config{
		LLMDefault: "stub/chat",
		Providers: map[string]config.LLMProviderConfig{
			"stub": {Name: "stub", BaseURL: "https://example.invalid", Model: "chat", APIKey: "k"},
		},
	}
	learn := &stubLearning{}
	vocab := &stubVocab{}
	llm := stubLLM{response: "```json\n{\"written_english\":\"We shipped the catalog refactor ahead of schedule.\",\"spoken_english\":\"We got the catalog update out the door early.\",\"key_phrases\":[{\"term\":\"ahead of schedule\",\"phonetic\":\"/əˈhed əv ˈskedʒuːl/\",\"meaning\":\"提前完成\",\"example\":\"We finished ahead of schedule.\"}]}\n```"}

	svc := english1000h.NewService(
		english1000h.NewRepository(db),
		cfg,
		llm,
		learn,
		vocab,
		english1000h.WithVendorDir(vendorDir),
	)

	// 1. Overview shows installed repo + ordered sections
	ov, err := svc.Overview(ctx, 1)
	require.NoError(t, err)
	assert.True(t, ov.Installed)
	assert.Equal(t, 2, ov.Summary.TotalLessons)
	assert.Equal(t, 10, ov.Summary.NextMilestoneHours)

	// 2. Get lesson + save completion & log to learning
	lesson, err := svc.GetLesson(ctx, 1, lessonPath)
	require.NoError(t, err)
	assert.Contains(t, lesson.ContentMarkdown, "`⟦ə⟧`")

	done := true
	notes := "重点关注 schwa 发音"
	prog, err := svc.SaveLessonProgress(ctx, 1, english1000h.LessonProgressInput{
		LessonPath:    lessonPath,
		Completed:     &done,
		AddMinutes:    25,
		Notes:         &notes,
		LogToLearning: true,
	})
	require.NoError(t, err)
	assert.True(t, prog.Completed)
	assert.Equal(t, 25, prog.ReadMinutes)
	require.Len(t, learn.logs, 1)

	// 3. AI rewrite Chinese draft
	rewritten, err := svc.RewriteChinese(ctx, english1000h.RewriteInput{
		ChineseDraft: "我们提前完成了目录重构。",
		Topic:        "工作站会",
	})
	require.NoError(t, err)
	assert.Equal(t, "stub/chat", rewritten.Model)
	assert.Contains(t, rewritten.SpokenEnglish, "out the door")
	require.Len(t, rewritten.KeyPhrases, 1)

	// 4. Create drill & checkin
	drill, err := svc.CreateDrill(ctx, 1, english1000h.DrillInput{
		Title:          "站会汇报",
		ChineseDraft:   "我们提前完成了目录重构。",
		WrittenEnglish: rewritten.WrittenEnglish,
		SpokenEnglish:  rewritten.SpokenEnglish,
		KeyPhrases:     rewritten.KeyPhrases,
		ModelUsed:      rewritten.Model,
	})
	require.NoError(t, err)
	assert.Equal(t, "practicing", drill.Status)

	checked, err := svc.CheckinDrill(ctx, 1, drill.ID, english1000h.CheckinInput{
		DurationMinutes: 35,
		ShadowCount:     5,
		MarkCompleted:   true,
		Summary:         "跟读流利",
	})
	require.NoError(t, err)
	assert.Equal(t, "completed", checked.Status)
	assert.Equal(t, 35, checked.PracticeMinutes)
	assert.Equal(t, 5, checked.ShadowCount)
	assert.Equal(t, uint64(2), checked.LearningLogID)

	// 5. Verify accumulated 1000h totals (25 + 35 = 60 minutes = 1 hour)
	ov, err = svc.Overview(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, 60, ov.Summary.TotalMinutes)
	assert.Equal(t, 1.0, ov.Summary.TotalHours)
	assert.Equal(t, 1, ov.Summary.CompletedLessons)
	assert.Equal(t, 1, ov.Summary.CompletedDrills)
	assert.GreaterOrEqual(t, ov.Summary.StreakDays, 1)

	// 6. Quick add phrase to English vocab with default "1000小时" tag
	_, err = svc.QuickAddVocab(ctx, 1, english1000h.QuickAddVocabInput{
		Term:    "ahead of schedule",
		Meaning: "提前完成",
		Tags:    []string{"职场"},
	})
	require.NoError(t, err)
	require.Len(t, vocab.added, 1)
	assert.Contains(t, vocab.added[0].Tags, "1000小时")
	assert.Contains(t, vocab.added[0].Tags, "职场")
}
