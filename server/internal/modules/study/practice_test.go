package study

import (
	"context"
	"encoding/json"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/stretchr/testify/require"
	"sync"
	"testing"
)

func fixtureQuestions() []Question {
	return []Question{{ID: "q1", Type: "single", Prompt: "一半对应哪个分数？", Options: []string{"1/2", "1/3"}, Answer: "0", Explanation: "均分成两份取其中一份"}, {ID: "q2", Type: "boolean", Prompt: "分数能表示整体的一部分。", Options: []string{}, Answer: "true", Explanation: "分母表示均分份数"}, {ID: "q3", Type: "short", Prompt: "请举一个分数例子。", Options: []string{}, Answer: "半块蛋糕", Explanation: "说明整体如何等分"}}
}
func practiceFixture(t *testing.T) (*Service, *PracticeDTO) {
	t.Helper()
	svc, generator := testService(t)
	encoded, _ := json.Marshal(map[string]any{"title": "分数巩固", "questions": fixtureQuestions()})
	generator.output = string(encoded)
	practice, err := svc.CreatePractice(context.Background(), 7, PracticeInput{PointID: 1, Difficulty: "basic", Count: 3})
	require.NoError(t, err)
	return svc, practice
}
func TestPracticeAnswersHiddenAndSubmissionLifecycle(t *testing.T) {
	svc, practice := practiceFixture(t)
	ctx := context.Background()
	encoded, err := json.Marshal(practice)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), `"answer"`)
	require.NotContains(t, string(encoded), `"explanation"`)
	input := SubmitInput{IdempotencyKey: "submission-key-01", Answers: map[string]string{"q1": "1", "q2": "true", "q3": "一块蛋糕分两半"}}
	attempt, err := svc.Submit(ctx, 7, practice.ID, input)
	require.NoError(t, err)
	require.Equal(t, 1, attempt.Correct)
	require.Equal(t, 2, attempt.ObjectiveCount)
	require.Nil(t, attempt.Results[2].Correct)
	require.False(t, *attempt.Results[0].Correct)
	require.Equal(t, "0", attempt.Results[0].Answer)
	repeated, err := svc.Submit(ctx, 7, practice.ID, input)
	require.NoError(t, err)
	require.Equal(t, attempt.ID, repeated.ID)
	input.Answers["q1"] = "0"
	_, err = svc.Submit(ctx, 7, practice.ID, input)
	require.ErrorIs(t, err, errs.ErrConflict)
	input.IdempotencyKey = "submission-key-02"
	second, err := svc.Submit(ctx, 7, practice.ID, input)
	require.NoError(t, err)
	require.NotEqual(t, attempt.ID, second.ID)
	require.Equal(t, 2, second.Correct)
	assessed, err := svc.SelfAssess(ctx, 7, attempt.ID, map[string]string{"q3": "review"})
	require.NoError(t, err)
	require.Equal(t, "review", assessed.Results[2].SelfAssessment)
	require.Nil(t, assessed.Results[2].Correct)
	_, err = svc.SelfAssess(ctx, 7, attempt.ID, map[string]string{"q1": "understood"})
	require.ErrorIs(t, err, errs.ErrBadRequest)
	_, err = svc.SelfAssess(ctx, 8, attempt.ID, map[string]string{"q3": "review"})
	require.ErrorIs(t, err, errs.ErrNotFound)
	_, err = svc.Submit(ctx, 8, practice.ID, input)
	require.ErrorIs(t, err, errs.ErrNotFound)
	_, total, err := svc.Attempts(ctx, 7, practice.ID, httpx.PageQuery{})
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	public, err := svc.GetPractice(ctx, 7, practice.ID)
	require.NoError(t, err)
	encoded, _ = json.Marshal(public)
	require.NotContains(t, string(encoded), `"answer"`)
	for _, answers := range []map[string]string{{"q1": "0"}, {"q1": "99", "q2": "true", "q3": "回答"}, {"q1": "0", "q2": "maybe", "q3": "回答"}, {"q1": "0", "q2": "true", "unknown": "回答"}} {
		_, err := svc.Submit(ctx, 7, practice.ID, SubmitInput{IdempotencyKey: "invalid-submission", Answers: answers})
		require.ErrorIs(t, err, errs.ErrBadRequest)
	}
}
func TestPracticeValidationAndConcurrentRetry(t *testing.T) {
	questions := fixtureQuestions()
	require.True(t, validQuestions(questions, 3))
	require.False(t, validQuestions(questions, 5))
	questions[0].Answer = "9"
	require.False(t, validQuestions(questions, 3))
	questions = fixtureQuestions()
	questions[1].ID = "q1"
	require.False(t, validQuestions(questions, 3))
	svc, practice := practiceFixture(t)
	input := SubmitInput{IdempotencyKey: "concurrent-submit", Answers: map[string]string{"q1": "0", "q2": "true", "q3": "解释"}}
	var group sync.WaitGroup
	errors := make(chan error, 5)
	ids := make(chan uint64, 5)
	for range 5 {
		group.Add(1)
		go func() {
			defer group.Done()
			result, err := svc.Submit(context.Background(), 7, practice.ID, input)
			errors <- err
			if result != nil {
				ids <- result.ID
			}
		}()
	}
	group.Wait()
	close(errors)
	close(ids)
	for err := range errors {
		require.NoError(t, err)
	}
	var expected uint64
	for id := range ids {
		if expected == 0 {
			expected = id
		}
		require.Equal(t, expected, id)
	}
	_, total, err := svc.Attempts(context.Background(), 7, practice.ID, httpx.PageQuery{})
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
}

func TestMalformedPracticeDoesNotPersist(t *testing.T) {
	svc, generator := testService(t)
	for _, output := range []string{`not-json`, `{"title":"练习","questions":[]}`, `{"title":"练习","questions":[{"id":"q1","type":"single","prompt":"题目","options":["A","B"],"answer":"99","explanation":"解析"}]}`} {
		generator.output = output
		_, err := svc.CreatePractice(context.Background(), 7, PracticeInput{PointID: 1, Difficulty: "basic", Count: 3})
		require.Error(t, err)
	}
	_, total, err := svc.Practices(context.Background(), 7, 1, httpx.PageQuery{})
	require.NoError(t, err)
	require.Zero(t, total)
}
