package language

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// ProfileInput creates or updates a language profile.
type ProfileInput struct {
	LanguageCode     string   `json:"language_code" binding:"omitempty,max=16"`
	LanguageName     string   `json:"language_name" binding:"omitempty,max=64"`
	CurrentLevel     string   `json:"current_level" binding:"omitempty,max=32"`
	TargetLevel      string   `json:"target_level" binding:"omitempty,max=32"`
	BaseVocabSize    *int     `json:"base_vocab_size" binding:"omitempty,min=0,max=200000"`
	TargetVocabSize  *int     `json:"target_vocab_size" binding:"omitempty,min=10,max=200000"`
	ListeningScore   *float64 `json:"listening_score" binding:"omitempty,min=0,max=100"`
	SpeakingScore    *float64 `json:"speaking_score" binding:"omitempty,min=0,max=100"`
	ReadingScore     *float64 `json:"reading_score" binding:"omitempty,min=0,max=100"`
	WritingScore     *float64 `json:"writing_score" binding:"omitempty,min=0,max=100"`
	ImmersionMinutes *int     `json:"immersion_minutes" binding:"omitempty,min=0,max=1000000"`
	Notes            *string  `json:"notes" binding:"omitempty,max=512"`
	Template         string   `json:"template" binding:"omitempty,max=32"`
}

// VocabInput creates or updates a vocabulary item.
type VocabInput struct {
	LanguageCode string   `json:"language_code" binding:"required,max=16"`
	Term         string   `json:"term" binding:"required,max=128"`
	Phonetic     string   `json:"phonetic" binding:"max=128"`
	PartOfSpeech string   `json:"part_of_speech" binding:"max=32"`
	Meaning      string   `json:"meaning" binding:"required,max=512"`
	Example      string   `json:"example" binding:"max=1024"`
	Topic        string   `json:"topic" binding:"max=64"`
	Tags         []string `json:"tags"`
	BookIDs      []uint64 `json:"book_ids"`
	Status       string   `json:"status" binding:"omitempty,oneof=new learning familiar mastered"`
	Proficiency  *float64 `json:"proficiency" binding:"omitempty,min=0,max=100"`
}

// VocabQuery filters vocabulary items.
type VocabQuery struct {
	httpx.PageQuery
	LanguageCode string `form:"language_code" binding:"omitempty,max=16"`
	BookID       uint64 `form:"book_id"`
	Tag          string `form:"tag" binding:"omitempty,max=64"`
	Status       string `form:"status" binding:"omitempty,oneof=new learning familiar mastered"`
	Topic        string `form:"topic" binding:"omitempty,max=64"`
	Keyword      string `form:"keyword" binding:"omitempty,max=64"`
	DueOnly      bool   `form:"due_only"`
}

// ReviewVocabInput records a flashcard review on a vocabulary item.
type ReviewVocabInput struct {
	Outcome string `json:"outcome" binding:"required,oneof=known fuzzy forgot mastered"`
}

// GrammarInput creates or updates a grammar topic.
type GrammarInput struct {
	LanguageCode string   `json:"language_code" binding:"required,max=16"`
	Category     string   `json:"category" binding:"required,max=64"`
	Title        string   `json:"title" binding:"required,max=128"`
	Summary      string   `json:"summary" binding:"max=1024"`
	ExampleNote  string   `json:"example_note" binding:"max=1024"`
	Difficulty   int      `json:"difficulty" binding:"omitempty,min=1,max=5"`
	MasteryScore *float64 `json:"mastery_score" binding:"omitempty,min=0,max=100"`
}

// GrammarQuery filters grammar topics.
type GrammarQuery struct {
	LanguageCode string `form:"language_code" binding:"omitempty,max=16"`
	Category     string `form:"category" binding:"omitempty,max=64"`
}

// ServiceOption customizes optional Service dependencies (such as dataset HTTP fetcher in tests).
type ServiceOption func(*service)

// WithDatasetFetcher injects a custom DatasetFetcher (used in tests/offline environments).
func WithDatasetFetcher(f DatasetFetcher) ServiceOption {
	return func(s *service) {
		if f != nil {
			s.fetcher = f
		}
	}
}

// WithVendorDir configures the root directory holding locally shallow-cloned datasets (data/vendor).
func WithVendorDir(dir string) ServiceOption {
	return func(s *service) {
		s.vendor = NewVendorStore(dir)
	}
}

// Service is the language learning use-case API.
type Service interface {
	Overview(ctx context.Context, userID uint64) ([]LanguageSummaryDTO, error)
	SaveProfile(ctx context.Context, userID uint64, code string, in ProfileInput) (*LanguageSummaryDTO, error)
	DeleteProfile(ctx context.Context, userID uint64, code string) error
	ApplyTemplate(ctx context.Context, userID uint64, templateCode string) (*LanguageSummaryDTO, error)

	// Wordbooks, Catalog & Dataset Imports
	ListCatalogBooks(ctx context.Context, userID uint64, languageCode string) ([]CatalogBookDTO, error)
	SubscribeCatalogBook(ctx context.Context, userID uint64, catalogCode string) (*VocabBookDTO, error)
	ListDatasetPresets(ctx context.Context, languageCode string) ([]DatasetPresetDTO, error)
	ListVendorDatasets(ctx context.Context, languageCode string) ([]VendorCatalogDTO, error)
	ListWordbooks(ctx context.Context, userID uint64, languageCode string) ([]VocabBookDTO, error)
	CreateWordbook(ctx context.Context, userID uint64, in VocabBookInput) (*VocabBookDTO, error)
	UpdateWordbook(ctx context.Context, userID, id uint64, in VocabBookUpdateInput) (*VocabBookDTO, error)
	DeleteWordbook(ctx context.Context, userID, id uint64) error
	AddItemsToWordbook(ctx context.Context, userID, bookID uint64, vocabIDs []uint64) (*VocabBookDTO, error)
	RemoveItemFromWordbook(ctx context.Context, userID, bookID, vocabID uint64) error

	// Vocabulary, Tags & Flashcard Study Queue
	ListVocab(ctx context.Context, userID uint64, q VocabQuery) ([]VocabItemDTO, int64, error)
	CreateVocab(ctx context.Context, userID uint64, in VocabInput) (*VocabItemDTO, error)
	UpdateVocab(ctx context.Context, userID, id uint64, in VocabInput) (*VocabItemDTO, error)
	ReviewVocab(ctx context.Context, userID, id uint64, in ReviewVocabInput) (*VocabItemDTO, error)
	DeleteVocab(ctx context.Context, userID, id uint64) error
	ListTags(ctx context.Context, userID uint64, languageCode string) ([]TagSummaryDTO, error)
	BatchUpdateVocabTags(ctx context.Context, userID uint64, in BatchVocabTagsInput) (*BatchTagResultDTO, error)
	ImportVocab(ctx context.Context, userID uint64, in ImportVocabInput) (*ImportResultDTO, error)
	ImportVocabFile(ctx context.Context, userID uint64, in ImportFileInput) (*ImportResultDTO, error)
	ImportVocabRemote(ctx context.Context, userID uint64, in ImportRemoteInput) (*ImportResultDTO, error)
	ImportVocabVendor(ctx context.Context, userID uint64, in ImportVendorInput) (*ImportResultDTO, error)
	BuildStudySession(ctx context.Context, userID uint64, q StudySessionQuery) (*StudySessionDTO, error)

	// Grammar
	ListGrammar(ctx context.Context, userID uint64, q GrammarQuery) ([]GrammarTopicDTO, error)
	CreateGrammar(ctx context.Context, userID uint64, in GrammarInput) (*GrammarTopicDTO, error)
	UpdateGrammar(ctx context.Context, userID, id uint64, in GrammarInput) (*GrammarTopicDTO, error)
	DeleteGrammar(ctx context.Context, userID, id uint64) error
}

// Errors.
var (
	ErrInvalidLanguageCode = errs.ErrValidation.WithMessage("无效的语种代码")
	ErrUnknownTemplate     = errs.ErrValidation.WithMessage("未知的语言预设模板")
	ErrVocabExists         = errs.ErrConflict.WithMessage("该语种下已存在相同单词")
	ErrGrammarExists       = errs.ErrConflict.WithMessage("该语种下已存在同名语法专题")
)

var defaultLanguageNames = map[string]string{
	"en": "英语 (English)",
	"ru": "俄语 (Русский язык)",
	"ja": "日语 (日本語)",
	"fr": "法语 (Français)",
	"de": "德语 (Deutsch)",
	"es": "西班牙语 (Español)",
}

type service struct {
	repo    Repository
	tx      database.Transactor
	fetcher DatasetFetcher
	vendor  *VendorStore
	now     func() time.Time
}

// NewService returns a language Service.
func NewService(repo Repository, tx database.Transactor, opts ...ServiceOption) Service {
	s := &service{
		repo:    repo,
		tx:      tx,
		fetcher: NewSafeDatasetFetcher(nil, 25*time.Second),
		vendor:  NewVendorStore(""),
		now:     time.Now,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func normalizeCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

func (s *service) buildSummary(ctx context.Context, p Profile) (LanguageSummaryDTO, error) {
	now := s.now()
	vocabs, err := s.repo.AllVocabByLanguage(ctx, p.UserID, p.LanguageCode)
	if err != nil {
		return LanguageSummaryDTO{}, err
	}
	grammars, err := s.repo.ListGrammar(ctx, p.UserID, p.LanguageCode, "")
	if err != nil {
		return LanguageSummaryDTO{}, err
	}

	var m MetricsDTO
	m.TrackedVocabTotal = len(vocabs)
	for _, v := range vocabs {
		switch v.Status {
		case StatusMastered:
			m.MasteredVocabCount++
		case StatusFamiliar:
			m.FamiliarVocabCount++
		case StatusLearning:
			m.LearningVocabCount++
		default:
			m.NewVocabCount++
		}
		if IsVocabDue(v, now) {
			m.DueVocabCount++
		}
	}
	m.EffectiveVocabSize = p.BaseVocabSize + m.MasteredVocabCount
	targetVocab := p.TargetVocabSize
	if targetVocab <= 0 {
		targetVocab = 3000
	}
	m.VocabProgressPct = round1(math.Min(100, float64(m.EffectiveVocabSize)/float64(targetVocab)*100))

	m.GrammarTotal = len(grammars)
	var grammarSum float64
	for _, g := range grammars {
		grammarSum += g.MasteryScore
		if g.MasteryScore >= 80 {
			m.GrammarMastered++
		}
	}
	if m.GrammarTotal > 0 {
		m.AvgGrammarScore = round1(grammarSum / float64(m.GrammarTotal))
	}

	// 6-dimension composite index: Vocabulary progress, Grammar mastery, Listening, Speaking, Reading, Writing
	m.OverallProficiency = round1((m.VocabProgressPct + m.AvgGrammarScore + p.ListeningScore + p.SpeakingScore + p.ReadingScore + p.WritingScore) / 6.0)

	return LanguageSummaryDTO{
		Profile: ToProfileDTO(p),
		Metrics: m,
	}, nil
}

func (s *service) Overview(ctx context.Context, userID uint64) ([]LanguageSummaryDTO, error) {
	profiles, err := s.repo.ListProfiles(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]LanguageSummaryDTO, 0, len(profiles))
	for _, p := range profiles {
		sum, err := s.buildSummary(ctx, p)
		if err != nil {
			return nil, err
		}
		out = append(out, sum)
	}
	return out, nil
}

func (s *service) SaveProfile(ctx context.Context, userID uint64, code string, in ProfileInput) (*LanguageSummaryDTO, error) {
	if code == "" {
		code = in.LanguageCode
	}
	code = normalizeCode(code)
	if code == "" {
		return nil, ErrInvalidLanguageCode
	}
	p, err := s.repo.FindProfile(ctx, userID, code)
	if err != nil {
		if !errors.Is(err, ErrProfileNotFound) {
			return nil, err
		}
		name := strings.TrimSpace(in.LanguageName)
		if name == "" {
			name = defaultLanguageNames[code]
		}
		if name == "" {
			name = strings.ToUpper(code)
		}
		p = &Profile{
			UserID:          userID,
			LanguageCode:    code,
			LanguageName:    name,
			CurrentLevel:    "A1",
			TargetLevel:     "B2",
			TargetVocabSize: 3000,
		}
	}
	if strings.TrimSpace(in.LanguageName) != "" {
		p.LanguageName = strings.TrimSpace(in.LanguageName)
	}
	if strings.TrimSpace(in.CurrentLevel) != "" {
		p.CurrentLevel = strings.TrimSpace(in.CurrentLevel)
	}
	if strings.TrimSpace(in.TargetLevel) != "" {
		p.TargetLevel = strings.TrimSpace(in.TargetLevel)
	}
	if in.BaseVocabSize != nil {
		p.BaseVocabSize = *in.BaseVocabSize
	}
	if in.TargetVocabSize != nil {
		p.TargetVocabSize = *in.TargetVocabSize
	}
	if in.ListeningScore != nil {
		p.ListeningScore = *in.ListeningScore
	}
	if in.SpeakingScore != nil {
		p.SpeakingScore = *in.SpeakingScore
	}
	if in.ReadingScore != nil {
		p.ReadingScore = *in.ReadingScore
	}
	if in.WritingScore != nil {
		p.WritingScore = *in.WritingScore
	}
	if in.ImmersionMinutes != nil {
		p.ImmersionMinutes = *in.ImmersionMinutes
	}
	if in.Notes != nil {
		p.Notes = strings.TrimSpace(*in.Notes)
	}
	if err := s.repo.UpsertProfile(ctx, p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Template) != "" {
		return s.ApplyTemplate(ctx, userID, in.Template)
	}
	sum, err := s.buildSummary(ctx, *p)
	if err != nil {
		return nil, err
	}
	return &sum, nil
}

func (s *service) DeleteProfile(ctx context.Context, userID uint64, code string) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		return s.repo.DeleteProfile(ctx, userID, normalizeCode(code))
	})
}

func (s *service) ApplyTemplate(ctx context.Context, userID uint64, templateCode string) (*LanguageSummaryDTO, error) {
	tpl, ok := builtinTemplates[strings.TrimSpace(templateCode)]
	if !ok {
		return nil, ErrUnknownTemplate
	}
	now := s.now().UTC()
	var profile *Profile
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		existing, err := s.repo.FindProfile(ctx, userID, tpl.LanguageCode)
		if err != nil {
			if !errors.Is(err, ErrProfileNotFound) {
				return err
			}
			existing = &Profile{
				UserID:          userID,
				LanguageCode:    tpl.LanguageCode,
				LanguageName:    tpl.LanguageName,
				CurrentLevel:    tpl.CurrentLevel,
				TargetLevel:     tpl.TargetLevel,
				BaseVocabSize:   tpl.BaseVocabSize,
				TargetVocabSize: tpl.TargetVocabSize,
				ListeningScore:  tpl.ListeningScore,
				SpeakingScore:   tpl.SpeakingScore,
				ReadingScore:    tpl.ReadingScore,
				WritingScore:    tpl.WritingScore,
			}
			if err := s.repo.UpsertProfile(ctx, existing); err != nil {
				return err
			}
		} else if existing.BaseVocabSize == 0 && existing.ListeningScore == 0 && existing.ReadingScore == 0 {
			existing.BaseVocabSize = tpl.BaseVocabSize
			existing.TargetVocabSize = tpl.TargetVocabSize
			existing.ListeningScore = tpl.ListeningScore
			existing.SpeakingScore = tpl.SpeakingScore
			existing.ReadingScore = tpl.ReadingScore
			existing.WritingScore = tpl.WritingScore
			if err := s.repo.UpsertProfile(ctx, existing); err != nil {
				return err
			}
		}
		profile = existing

		for _, vp := range tpl.Vocab {
			if _, err := s.repo.FindVocabByTerm(ctx, userID, tpl.LanguageCode, vp.Term); errors.Is(err, ErrVocabNotFound) {
				nextRev := scheduleNextReview(vp.Status, now)
				v := &VocabItem{
					UserID:         userID,
					LanguageCode:   tpl.LanguageCode,
					Term:           vp.Term,
					Phonetic:       vp.Phonetic,
					PartOfSpeech:   vp.PartOfSpeech,
					Meaning:        vp.Meaning,
					Example:        vp.Example,
					Topic:          vp.Topic,
					Status:         vp.Status,
					Proficiency:    vp.Proficiency,
					ReviewCount:    1,
					LastReviewedAt: &now,
					NextReviewAt:   &nextRev,
				}
				if err := s.repo.CreateVocab(ctx, v); err != nil {
					return err
				}
			}
		}

		for _, gp := range tpl.Grammar {
			if _, err := s.repo.FindGrammarByTitle(ctx, userID, tpl.LanguageCode, gp.Title); errors.Is(err, ErrGrammarNotFound) {
				g := &GrammarTopic{
					UserID:          userID,
					LanguageCode:    tpl.LanguageCode,
					Category:        gp.Category,
					Title:           gp.Title,
					Summary:         gp.Summary,
					ExampleNote:     gp.ExampleNote,
					Difficulty:      gp.Difficulty,
					MasteryScore:    gp.MasteryScore,
					ReviewCount:     1,
					LastPracticedAt: &now,
				}
				if err := s.repo.CreateGrammar(ctx, g); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sum, err := s.buildSummary(ctx, *profile)
	if err != nil {
		return nil, err
	}
	return &sum, nil
}

// ---- vocabulary ----

func statusFromProficiency(score float64) string {
	switch {
	case score >= 80:
		return StatusMastered
	case score >= 60:
		return StatusFamiliar
	case score >= 25:
		return StatusLearning
	default:
		return StatusNew
	}
}

func defaultProficiencyForStatus(status string) float64 {
	switch status {
	case StatusMastered:
		return 88
	case StatusFamiliar:
		return 68
	case StatusLearning:
		return 40
	default:
		return 15
	}
}

func scheduleNextReview(status string, now time.Time) time.Time {
	switch status {
	case StatusMastered:
		return now.Add(7 * 24 * time.Hour)
	case StatusFamiliar:
		return now.Add(3 * 24 * time.Hour)
	case StatusLearning:
		return now.Add(24 * time.Hour)
	default:
		return now
	}
}

func (s *service) ensureProfileExists(ctx context.Context, userID uint64, code string) error {
	if _, err := s.repo.FindProfile(ctx, userID, code); err != nil {
		if !errors.Is(err, ErrProfileNotFound) {
			return err
		}
		_, err = s.SaveProfile(ctx, userID, code, ProfileInput{LanguageCode: code})
		return err
	}
	return nil
}

func (s *service) ListVocab(ctx context.Context, userID uint64, q VocabQuery) ([]VocabItemDTO, int64, error) {
	now := s.now()
	f := VocabFilter{
		UserID:       userID,
		LanguageCode: normalizeCode(q.LanguageCode),
		BookID:       q.BookID,
		Tag:          strings.TrimSpace(q.Tag),
		Status:       q.Status,
		Topic:        strings.TrimSpace(q.Topic),
		Keyword:      strings.TrimSpace(q.Keyword),
	}
	if q.DueOnly {
		f.DueBefore = &now
	}
	items, total, err := s.repo.ListVocab(ctx, f, q.PageQuery)
	if err != nil {
		return nil, 0, err
	}
	dtos, err := s.hydrateVocabDTOs(ctx, userID, items, now)
	if err != nil {
		return nil, 0, err
	}
	return dtos, total, nil
}

func (s *service) CreateVocab(ctx context.Context, userID uint64, in VocabInput) (*VocabItemDTO, error) {
	code := normalizeCode(in.LanguageCode)
	term := strings.TrimSpace(in.Term)
	if code == "" || term == "" {
		return nil, ErrInvalidLanguageCode
	}
	if err := s.ensureProfileExists(ctx, userID, code); err != nil {
		return nil, err
	}
	validBooks, err := s.validateBooksForLanguage(ctx, userID, code, in.BookIDs)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.FindVocabByTerm(ctx, userID, code, term); err == nil {
		return nil, ErrVocabExists
	} else if !errors.Is(err, ErrVocabNotFound) {
		return nil, err
	}
	status := in.Status
	var prof float64
	if in.Proficiency != nil {
		prof = *in.Proficiency
		if status == "" {
			status = statusFromProficiency(prof)
		}
	} else {
		if status == "" {
			status = StatusNew
		}
		prof = defaultProficiencyForStatus(status)
	}
	now := s.now().UTC()
	nextRev := scheduleNextReview(status, now)
	v := &VocabItem{
		UserID:       userID,
		LanguageCode: code,
		Term:         term,
		Phonetic:     strings.TrimSpace(in.Phonetic),
		PartOfSpeech: strings.TrimSpace(in.PartOfSpeech),
		Meaning:      strings.TrimSpace(in.Meaning),
		Example:      strings.TrimSpace(in.Example),
		Topic:        strings.TrimSpace(in.Topic),
		Status:       status,
		Proficiency:  prof,
		NextReviewAt: &nextRev,
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.CreateVocab(ctx, v); err != nil {
			return err
		}
		if len(in.Tags) > 0 {
			if err := s.repo.ReplaceVocabTags(ctx, userID, code, v.ID, in.Tags, now); err != nil {
				return err
			}
		}
		if len(validBooks) > 0 {
			if err := s.repo.ReplaceVocabBooks(ctx, userID, v.ID, validBooks, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	dtos, err := s.hydrateVocabDTOs(ctx, userID, []VocabItem{*v}, now)
	if err != nil {
		return nil, err
	}
	return &dtos[0], nil
}

func (s *service) UpdateVocab(ctx context.Context, userID, id uint64, in VocabInput) (*VocabItemDTO, error) {
	v, err := s.repo.FindVocab(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	var validBooks []uint64
	if in.BookIDs != nil {
		validBooks, err = s.validateBooksForLanguage(ctx, userID, v.LanguageCode, in.BookIDs)
		if err != nil {
			return nil, err
		}
	}
	term := strings.TrimSpace(in.Term)
	if term != v.Term {
		if existing, err := s.repo.FindVocabByTerm(ctx, userID, v.LanguageCode, term); err == nil && existing.ID != v.ID {
			return nil, ErrVocabExists
		}
	}
	v.Term = term
	v.Phonetic = strings.TrimSpace(in.Phonetic)
	v.PartOfSpeech = strings.TrimSpace(in.PartOfSpeech)
	v.Meaning = strings.TrimSpace(in.Meaning)
	v.Example = strings.TrimSpace(in.Example)
	v.Topic = strings.TrimSpace(in.Topic)
	if in.Proficiency != nil {
		v.Proficiency = *in.Proficiency
		if in.Status == "" {
			v.Status = statusFromProficiency(v.Proficiency)
		}
	}
	if in.Status != "" {
		v.Status = in.Status
		if in.Proficiency == nil {
			v.Proficiency = defaultProficiencyForStatus(in.Status)
		}
	}
	now := s.now().UTC()
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.SaveVocab(ctx, v); err != nil {
			return err
		}
		if in.Tags != nil {
			if err := s.repo.ReplaceVocabTags(ctx, userID, v.LanguageCode, v.ID, in.Tags, now); err != nil {
				return err
			}
		}
		if in.BookIDs != nil {
			if err := s.repo.ReplaceVocabBooks(ctx, userID, v.ID, validBooks, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	dtos, err := s.hydrateVocabDTOs(ctx, userID, []VocabItem{*v}, s.now())
	if err != nil {
		return nil, err
	}
	return &dtos[0], nil
}

func (s *service) ReviewVocab(ctx context.Context, userID, id uint64, in ReviewVocabInput) (*VocabItemDTO, error) {
	v, err := s.repo.FindVocab(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	var next time.Time
	switch in.Outcome {
	case OutcomeMastered:
		v.Proficiency = math.Max(v.Proficiency, 95)
		v.Status = StatusMastered
		next = now.Add(14 * 24 * time.Hour)
	case OutcomeKnown:
		v.Proficiency = math.Min(100, math.Max(v.Proficiency+28, 65))
		v.Status = statusFromProficiency(v.Proficiency)
		next = scheduleNextReview(v.Status, now)
	case OutcomeFuzzy:
		v.Proficiency = math.Min(78, math.Max(35, v.Proficiency+10))
		v.Status = statusFromProficiency(v.Proficiency)
		next = scheduleNextReview(v.Status, now)
	case OutcomeForgot:
		v.Proficiency = math.Max(15, v.Proficiency*0.5)
		v.Status = statusFromProficiency(v.Proficiency)
		next = now
	}
	v.ReviewCount++
	v.LastReviewedAt = &now
	v.NextReviewAt = &next
	if err := s.repo.SaveVocab(ctx, v); err != nil {
		return nil, err
	}
	dtos, err := s.hydrateVocabDTOs(ctx, userID, []VocabItem{*v}, now)
	if err != nil {
		return nil, err
	}
	return &dtos[0], nil
}

func (s *service) DeleteVocab(ctx context.Context, userID, id uint64) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		return s.repo.DeleteVocab(ctx, userID, id)
	})
}

// ---- grammar ----

func (s *service) ListGrammar(ctx context.Context, userID uint64, q GrammarQuery) ([]GrammarTopicDTO, error) {
	items, err := s.repo.ListGrammar(ctx, userID, normalizeCode(q.LanguageCode), strings.TrimSpace(q.Category))
	if err != nil {
		return nil, err
	}
	return httpx.MapSlice(items, ToGrammarDTO), nil
}

func (s *service) CreateGrammar(ctx context.Context, userID uint64, in GrammarInput) (*GrammarTopicDTO, error) {
	code := normalizeCode(in.LanguageCode)
	title := strings.TrimSpace(in.Title)
	if code == "" || title == "" {
		return nil, ErrInvalidLanguageCode
	}
	if err := s.ensureProfileExists(ctx, userID, code); err != nil {
		return nil, err
	}
	if _, err := s.repo.FindGrammarByTitle(ctx, userID, code, title); err == nil {
		return nil, ErrGrammarExists
	} else if !errors.Is(err, ErrGrammarNotFound) {
		return nil, err
	}
	diff := in.Difficulty
	if diff <= 0 {
		diff = 2
	}
	var score float64
	if in.MasteryScore != nil {
		score = *in.MasteryScore
	}
	now := s.now().UTC()
	g := &GrammarTopic{
		UserID:          userID,
		LanguageCode:    code,
		Category:        strings.TrimSpace(in.Category),
		Title:           title,
		Summary:         strings.TrimSpace(in.Summary),
		ExampleNote:     strings.TrimSpace(in.ExampleNote),
		Difficulty:      diff,
		MasteryScore:    score,
		ReviewCount:     1,
		LastPracticedAt: &now,
	}
	if err := s.repo.CreateGrammar(ctx, g); err != nil {
		return nil, err
	}
	dto := ToGrammarDTO(*g)
	return &dto, nil
}

func (s *service) UpdateGrammar(ctx context.Context, userID, id uint64, in GrammarInput) (*GrammarTopicDTO, error) {
	g, err := s.repo.FindGrammar(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	title := strings.TrimSpace(in.Title)
	if title != "" && title != g.Title {
		if existing, err := s.repo.FindGrammarByTitle(ctx, userID, g.LanguageCode, title); err == nil && existing.ID != g.ID {
			return nil, ErrGrammarExists
		}
		g.Title = title
	}
	if strings.TrimSpace(in.Category) != "" {
		g.Category = strings.TrimSpace(in.Category)
	}
	g.Summary = strings.TrimSpace(in.Summary)
	g.ExampleNote = strings.TrimSpace(in.ExampleNote)
	if in.Difficulty > 0 {
		g.Difficulty = in.Difficulty
	}
	if in.MasteryScore != nil {
		g.MasteryScore = *in.MasteryScore
		g.ReviewCount++
		now := s.now().UTC()
		g.LastPracticedAt = &now
	}
	if err := s.repo.SaveGrammar(ctx, g); err != nil {
		return nil, err
	}
	dto := ToGrammarDTO(*g)
	return &dto, nil
}

func (s *service) DeleteGrammar(ctx context.Context, userID, id uint64) error {
	return s.repo.DeleteGrammar(ctx, userID, id)
}
