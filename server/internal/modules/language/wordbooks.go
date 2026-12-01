package language

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

// VocabBookInput creates a custom wordbook.
type VocabBookInput struct {
	LanguageCode string   `json:"language_code" binding:"required,max=16"`
	Name         string   `json:"name" binding:"required,max=96"`
	Description  string   `json:"description" binding:"max=512"`
	CoverColor   string   `json:"cover_color" binding:"max=16"`
	DailyGoal    *int     `json:"daily_goal" binding:"omitempty,min=5,max=200"`
	Tags         []string `json:"tags"`
}

// VocabBookUpdateInput updates an existing wordbook's metadata.
type VocabBookUpdateInput struct {
	Name        string   `json:"name" binding:"required,max=96"`
	Description string   `json:"description" binding:"max=512"`
	CoverColor  string   `json:"cover_color" binding:"max=16"`
	DailyGoal   *int     `json:"daily_goal" binding:"omitempty,min=5,max=200"`
	Tags        []string `json:"tags"`
}

// BatchVocabTagsInput adds and/or removes custom tags across multiple vocabulary items.
type BatchVocabTagsInput struct {
	VocabIDs   []uint64 `json:"vocab_ids" binding:"required,min=1,max=500"`
	AddTags    []string `json:"add_tags"`
	RemoveTags []string `json:"remove_tags"`
}

// ImportVocabInput imports vocabulary entries via JSON array or pasted delimited/TXT text.
type ImportVocabInput struct {
	LanguageCode string           `json:"language_code" binding:"required,max=16"`
	BookID       *uint64          `json:"book_id"`
	BookName     string           `json:"book_name" binding:"max=96"`
	DefaultTags  []string         `json:"default_tags"`
	Format       string           `json:"format" binding:"max=32"`
	RawText      string           `json:"raw_text"`
	Items        []ParsedVocabRow `json:"items"`
	Offset       int              `json:"offset" binding:"min=0"`
	Limit        int              `json:"limit" binding:"min=0,max=10000"`
}

// ImportFileInput imports vocabulary entries from an uploaded .xlsx/.txt/.csv/.tsv file.
type ImportFileInput struct {
	LanguageCode string
	Filename     string
	Data         []byte
	BookID       *uint64
	BookName     string
	DefaultTags  []string
	Offset       int
	Limit        int
}

// ImportRemoteInput imports vocabulary entries from an allowlisted GitHub repository URL.
type ImportRemoteInput struct {
	LanguageCode string   `json:"language_code" binding:"required,max=16"`
	SourceURL    string   `json:"source_url" binding:"required,max=1024"`
	BookID       *uint64  `json:"book_id"`
	BookName     string   `json:"book_name" binding:"max=96"`
	DefaultTags  []string `json:"default_tags"`
	Offset       int      `json:"offset" binding:"min=0"`
	Limit        int      `json:"limit" binding:"min=0,max=10000"`
}

// ImportVendorInput imports vocabulary entries directly from a locally cloned data/vendor dataset file.
type ImportVendorInput struct {
	LanguageCode string   `json:"language_code" binding:"required,max=16"`
	Repo         string   `json:"repo" binding:"required,max=96"`
	RelativePath string   `json:"relative_path" binding:"required,max=512"`
	BookID       *uint64  `json:"book_id"`
	BookName     string   `json:"book_name" binding:"max=96"`
	DefaultTags  []string `json:"default_tags"`
	Offset       int      `json:"offset" binding:"min=0"`
	Limit        int      `json:"limit" binding:"min=0,max=10000"`
}

// StudySessionQuery configures a flashcard study queue.
type StudySessionQuery struct {
	LanguageCode string `form:"language_code" binding:"required,max=16"`
	BookID       uint64 `form:"book_id"`
	Tag          string `form:"tag" binding:"omitempty,max=64"`
	Mode         string `form:"mode" binding:"omitempty,oneof=due_and_new due_only new_only all"`
	Limit        int    `form:"limit" binding:"omitempty,min=1,max=100"`
}

var (
	ErrUnknownCatalogBook  = errs.ErrValidation.WithMessage("未知的官方内置词书")
	ErrWordbookExists      = errs.ErrConflict.WithMessage("该语种下已存在同名单词本")
	ErrInvalidWordbookLink = errs.ErrValidation.WithMessage("所选单词本不存在或与当前语种不匹配")
	hexColorRe             = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func sanitizeCoverColor(c string) string {
	c = strings.TrimSpace(c)
	if hexColorRe.MatchString(c) {
		return strings.ToLower(c)
	}
	return "#0f766e"
}

func (s *service) hydrateVocabDTOs(ctx context.Context, userID uint64, items []VocabItem, now time.Time) ([]VocabItemDTO, error) {
	if len(items) == 0 {
		return []VocabItemDTO{}, nil
	}
	ids := make([]uint64, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	tagsMap, err := s.repo.MapTagsByVocabIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	booksMap, err := s.repo.MapBooksByVocabIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]VocabItemDTO, len(items))
	for i, it := range items {
		out[i] = ToVocabDTOWithMeta(it, now, tagsMap[it.ID], booksMap[it.ID])
	}
	return out, nil
}

func (s *service) buildBookDTO(ctx context.Context, userID uint64, b VocabBook) (*VocabBookDTO, error) {
	statsMap, err := s.repo.CountBookStats(ctx, userID, []uint64{b.ID}, s.now())
	if err != nil {
		return nil, err
	}
	dto := ToVocabBookDTO(b, statsMap[b.ID])
	return &dto, nil
}

func (s *service) validateBooksForLanguage(ctx context.Context, userID uint64, code string, bookIDs []uint64) ([]uint64, error) {
	if len(bookIDs) == 0 {
		return nil, nil
	}
	seen := make(map[uint64]bool, len(bookIDs))
	unique := make([]uint64, 0, len(bookIDs))
	for _, id := range bookIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	if len(unique) == 0 {
		return nil, nil
	}
	books, err := s.repo.FindBooksByIDs(ctx, userID, unique)
	if err != nil {
		return nil, err
	}
	if len(books) != len(unique) {
		return nil, ErrInvalidWordbookLink
	}
	for _, b := range books {
		if b.LanguageCode != code {
			return nil, ErrInvalidWordbookLink
		}
	}
	return unique, nil
}

// ListCatalogBooks returns official built-in wordbooks annotated with the user's subscription state.
func (s *service) ListCatalogBooks(ctx context.Context, userID uint64, languageCode string) ([]CatalogBookDTO, error) {
	code := normalizeCode(languageCode)
	userBooks, err := s.repo.ListBooks(ctx, userID, code)
	if err != nil {
		return nil, err
	}
	byCatalog := make(map[string]uint64, len(userBooks))
	for _, b := range userBooks {
		if b.CatalogCode != "" {
			byCatalog[b.CatalogCode] = b.ID
		}
	}

	out := make([]CatalogBookDTO, 0, len(officialCatalogOrder))
	for _, catCode := range officialCatalogOrder {
		cb := officialCatalogBooks[catCode]
		if code != "" && cb.LanguageCode != code {
			continue
		}
		samples := make([]string, 0, min(6, len(cb.Words)))
		for i := 0; i < len(cb.Words) && i < 6; i++ {
			samples = append(samples, cb.Words[i].Term)
		}
		var userBookID *uint64
		subscribed := false
		if id, ok := byCatalog[cb.Code]; ok {
			idCopy := id
			userBookID = &idCopy
			subscribed = true
		}
		out = append(out, CatalogBookDTO{
			Code:         cb.Code,
			LanguageCode: cb.LanguageCode,
			Name:         cb.Name,
			Category:     cb.Category,
			Level:        cb.Level,
			Description:  cb.Description,
			CoverColor:   cb.CoverColor,
			WordCount:    len(cb.Words),
			DefaultTags:  append([]string{}, cb.DefaultTags...),
			SampleTerms:  samples,
			Subscribed:   subscribed,
			UserBookID:   userBookID,
		})
	}
	return out, nil
}

// ListDatasetPresets returns curated presets for lilinji/English and Badestrand/russian-dictionary.
func (s *service) ListDatasetPresets(_ context.Context, languageCode string) ([]DatasetPresetDTO, error) {
	code := normalizeCode(languageCode)
	out := make([]DatasetPresetDTO, 0, len(builtinDatasetPresets))
	for _, p := range builtinDatasetPresets {
		if code != "" && p.LanguageCode != code {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

// ListVendorDatasets scans locally shallow-cloned repositories under data/vendor.
func (s *service) ListVendorDatasets(_ context.Context, languageCode string) ([]VendorCatalogDTO, error) {
	return s.vendor.ListCatalogs(languageCode), nil
}

// SubscribeCatalogBook idempotently subscribes a user to an official built-in wordbook.
func (s *service) SubscribeCatalogBook(ctx context.Context, userID uint64, catalogCode string) (*VocabBookDTO, error) {
	cb, ok := officialCatalogBooks[strings.TrimSpace(catalogCode)]
	if !ok {
		return nil, ErrUnknownCatalogBook
	}
	if err := s.ensureProfileExists(ctx, userID, cb.LanguageCode); err != nil {
		return nil, err
	}

	rows := make([]ParsedVocabRow, len(cb.Words))
	for i, w := range cb.Words {
		rows[i] = sanitizeParsedRow(ParsedVocabRow{
			Term:         w.Term,
			Phonetic:     w.Phonetic,
			PartOfSpeech: w.PartOfSpeech,
			Meaning:      w.Meaning,
			Example:      w.Example,
			Topic:        w.Topic,
			Tags:         w.Tags,
		})
	}

	var resultBook VocabBook
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		book, err := s.repo.FindBookByCatalog(ctx, userID, cb.LanguageCode, cb.Code)
		if err != nil {
			if !errors.Is(err, ErrWordbookNotFound) {
				return err
			}
			// Check if a book with same name exists without catalog code
			byName, nameErr := s.repo.FindBookByName(ctx, userID, cb.LanguageCode, cb.Name)
			if nameErr == nil {
				byName.SourceType = BookSourceBuiltin
				byName.CatalogCode = cb.Code
				if err := s.repo.SaveBook(ctx, byName); err != nil {
					return err
				}
				book = byName
			} else {
				book = &VocabBook{
					UserID:       userID,
					LanguageCode: cb.LanguageCode,
					Name:         cb.Name,
					Description:  cb.Description,
					SourceType:   BookSourceBuiltin,
					CatalogCode:  cb.Code,
					CoverColor:   cb.CoverColor,
					DailyGoal:    20,
					TagsJSON:     encodeTagsJSON(cb.DefaultTags),
				}
				if err := s.repo.CreateBook(ctx, book); err != nil {
					return err
				}
			}
		}
		resultBook = *book
		_, _, err = s.bulkUpsertAndAttachTx(ctx, userID, cb.LanguageCode, &book.ID, cb.DefaultTags, rows)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.buildBookDTO(ctx, userID, resultBook)
}

// ListWordbooks lists all wordbooks of a user (optionally filtered by language) with live mastery stats.
func (s *service) ListWordbooks(ctx context.Context, userID uint64, languageCode string) ([]VocabBookDTO, error) {
	books, err := s.repo.ListBooks(ctx, userID, normalizeCode(languageCode))
	if err != nil {
		return nil, err
	}
	if len(books) == 0 {
		return []VocabBookDTO{}, nil
	}
	ids := make([]uint64, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}
	statsMap, err := s.repo.CountBookStats(ctx, userID, ids, s.now())
	if err != nil {
		return nil, err
	}
	out := make([]VocabBookDTO, len(books))
	for i, b := range books {
		out[i] = ToVocabBookDTO(b, statsMap[b.ID])
	}
	return out, nil
}

// CreateWordbook creates a custom user wordbook.
func (s *service) CreateWordbook(ctx context.Context, userID uint64, in VocabBookInput) (*VocabBookDTO, error) {
	code := normalizeCode(in.LanguageCode)
	name := strings.TrimSpace(in.Name)
	if code == "" || name == "" {
		return nil, ErrInvalidLanguageCode
	}
	if err := s.ensureProfileExists(ctx, userID, code); err != nil {
		return nil, err
	}
	if _, err := s.repo.FindBookByName(ctx, userID, code, name); err == nil {
		return nil, ErrWordbookExists
	} else if !errors.Is(err, ErrWordbookNotFound) {
		return nil, err
	}
	goal := 20
	if in.DailyGoal != nil && *in.DailyGoal >= 5 {
		goal = *in.DailyGoal
	}
	b := &VocabBook{
		UserID:       userID,
		LanguageCode: code,
		Name:         name,
		Description:  strings.TrimSpace(in.Description),
		SourceType:   BookSourceCustom,
		CoverColor:   sanitizeCoverColor(in.CoverColor),
		DailyGoal:    goal,
		TagsJSON:     encodeTagsJSON(in.Tags),
	}
	if err := s.repo.CreateBook(ctx, b); err != nil {
		return nil, err
	}
	dto := ToVocabBookDTO(*b, VocabBookStats{})
	return &dto, nil
}

// UpdateWordbook updates a wordbook's metadata.
func (s *service) UpdateWordbook(ctx context.Context, userID, id uint64, in VocabBookUpdateInput) (*VocabBookDTO, error) {
	b, err := s.repo.FindBook(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name != "" && name != b.Name {
		if existing, err := s.repo.FindBookByName(ctx, userID, b.LanguageCode, name); err == nil && existing.ID != b.ID {
			return nil, ErrWordbookExists
		}
		b.Name = name
	}
	b.Description = strings.TrimSpace(in.Description)
	if strings.TrimSpace(in.CoverColor) != "" {
		b.CoverColor = sanitizeCoverColor(in.CoverColor)
	}
	if in.DailyGoal != nil && *in.DailyGoal >= 5 {
		b.DailyGoal = *in.DailyGoal
	}
	if in.Tags != nil {
		b.TagsJSON = encodeTagsJSON(in.Tags)
	}
	if err := s.repo.SaveBook(ctx, b); err != nil {
		return nil, err
	}
	return s.buildBookDTO(ctx, userID, *b)
}

// DeleteWordbook deletes a wordbook and its item links while preserving underlying vocabulary mastery.
func (s *service) DeleteWordbook(ctx context.Context, userID, id uint64) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		return s.repo.DeleteBook(ctx, userID, id)
	})
}

// AddItemsToWordbook attaches existing vocabulary items of the same language to a wordbook.
func (s *service) AddItemsToWordbook(ctx context.Context, userID, bookID uint64, vocabIDs []uint64) (*VocabBookDTO, error) {
	book, err := s.repo.FindBook(ctx, userID, bookID)
	if err != nil {
		return nil, err
	}
	vocabs, err := s.repo.FindVocabsByIDs(ctx, userID, vocabIDs)
	if err != nil {
		return nil, err
	}
	if len(vocabs) != len(dedupeUint64(vocabIDs)) {
		return nil, ErrVocabNotFound
	}
	for _, v := range vocabs {
		if v.LanguageCode != book.LanguageCode {
			return nil, ErrInvalidWordbookLink
		}
	}

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		existingMap, err := s.repo.ListBookVocabIDs(ctx, userID, bookID)
		if err != nil {
			return err
		}
		now := s.now().UTC()
		nextOrder := len(existingMap)
		toAdd := make([]VocabBookItem, 0, len(vocabs))
		for _, v := range vocabs {
			if _, exists := existingMap[v.ID]; exists {
				continue
			}
			nextOrder++
			toAdd = append(toAdd, VocabBookItem{
				UserID:    userID,
				BookID:    bookID,
				VocabID:   v.ID,
				SortOrder: nextOrder,
				CreatedAt: now,
			})
		}
		return s.repo.CreateBookItemsBatch(ctx, toAdd)
	})
	if err != nil {
		return nil, err
	}
	return s.buildBookDTO(ctx, userID, *book)
}

// RemoveItemFromWordbook detaches one vocabulary item from a wordbook without deleting the word itself.
func (s *service) RemoveItemFromWordbook(ctx context.Context, userID, bookID, vocabID uint64) error {
	if _, err := s.repo.FindBook(ctx, userID, bookID); err != nil {
		return err
	}
	return s.repo.RemoveBookItem(ctx, userID, bookID, vocabID)
}

// ListTags lists distinct custom vocabulary tags and their usage counts for a language.
func (s *service) ListTags(ctx context.Context, userID uint64, languageCode string) ([]TagSummaryDTO, error) {
	return s.repo.ListTagSummaries(ctx, userID, normalizeCode(languageCode))
}

// BatchUpdateVocabTags adds and/or removes custom tags across multiple vocabulary items.
func (s *service) BatchUpdateVocabTags(ctx context.Context, userID uint64, in BatchVocabTagsInput) (*BatchTagResultDTO, error) {
	ids := dedupeUint64(in.VocabIDs)
	addTags := NormalizeTags(in.AddTags)
	removeTags := NormalizeTags(in.RemoveTags)
	if len(ids) == 0 || (len(addTags) == 0 && len(removeTags) == 0) {
		return nil, errs.ErrValidation.WithMessage("请选择单词并指定需要添加或移除的标签")
	}
	vocabs, err := s.repo.FindVocabsByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	if len(vocabs) != len(ids) {
		return nil, ErrVocabNotFound
	}

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if len(removeTags) > 0 {
			if err := s.repo.DeleteVocabTags(ctx, userID, ids, removeTags); err != nil {
				return err
			}
		}
		if len(addTags) > 0 {
			existingMap, err := s.repo.MapTagsByVocabIDs(ctx, userID, ids)
			if err != nil {
				return err
			}
			now := s.now().UTC()
			var toInsert []VocabItemTag
			for _, v := range vocabs {
				current := existingMap[v.ID]
				existingSet := make(map[string]bool, len(current))
				for _, t := range current {
					existingSet[strings.ToLower(t)] = true
				}
				count := len(current)
				for _, nt := range addTags {
					if count >= 12 {
						break
					}
					key := strings.ToLower(nt)
					if existingSet[key] {
						continue
					}
					existingSet[key] = true
					count++
					toInsert = append(toInsert, VocabItemTag{
						UserID:       userID,
						LanguageCode: v.LanguageCode,
						VocabID:      v.ID,
						Tag:          nt,
						CreatedAt:    now,
					})
				}
			}
			if err := s.repo.CreateVocabTagsBatch(ctx, toInsert); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &BatchTagResultDTO{UpdatedCount: len(vocabs)}, nil
}

// ImportVocab imports structured items or pasted delimited/TXT text.
func (s *service) ImportVocab(ctx context.Context, userID uint64, in ImportVocabInput) (*ImportResultDTO, error) {
	code := normalizeCode(in.LanguageCode)
	if code == "" {
		return nil, ErrInvalidLanguageCode
	}
	var parsed *DatasetParseResult
	var err error
	if len(in.Items) > 0 {
		limit := in.Limit
		if limit <= 0 || limit > maxImportBatchItems {
			limit = maxImportBatchItems
		}
		rows := make([]ParsedVocabRow, 0, min(len(in.Items), limit))
		skipped := 0
		validIdx := 0
		for _, r := range in.Items {
			if strings.TrimSpace(r.Term) == "" || strings.TrimSpace(r.Meaning) == "" {
				skipped++
				continue
			}
			if validIdx < in.Offset {
				validIdx++
				continue
			}
			if len(rows) >= limit {
				break
			}
			validIdx++
			rows = append(rows, sanitizeParsedRow(r))
		}
		if len(rows) == 0 {
			return nil, ErrEmptyImportPayload
		}
		parsed = &DatasetParseResult{Format: "items", Items: rows, SkippedCount: skipped}
	} else {
		parsed, err = ParseDatasetBytes("pasted.txt", []byte(in.RawText), DatasetParseOptions{
			Format: in.Format,
			Offset: in.Offset,
			Limit:  in.Limit,
		})
		if err != nil {
			return nil, err
		}
	}
	return s.commitDatasetImport(ctx, userID, code, BookSourceCustom, "", in.BookID, in.BookName, in.DefaultTags, parsed)
}

// ImportVocabFile imports an uploaded .xlsx, .txt, .csv, or .tsv vocabulary file.
func (s *service) ImportVocabFile(ctx context.Context, userID uint64, in ImportFileInput) (*ImportResultDTO, error) {
	code := normalizeCode(in.LanguageCode)
	if code == "" {
		return nil, ErrInvalidLanguageCode
	}
	parsed, err := ParseDatasetBytes(in.Filename, in.Data, DatasetParseOptions{
		Offset: in.Offset,
		Limit:  in.Limit,
	})
	if err != nil {
		return nil, err
	}
	bookName := strings.TrimSpace(in.BookName)
	if in.BookID == nil && bookName == "" && in.Filename != "" {
		ext := filepath.Ext(in.Filename)
		base := strings.TrimSuffix(filepath.Base(in.Filename), ext)
		bookName = truncateRunes(strings.TrimSpace(base), 80)
	}
	return s.commitDatasetImport(ctx, userID, code, BookSourceFile, "", in.BookID, bookName, in.DefaultTags, parsed)
}

// ImportVocabRemote fetches and imports a dataset file from github.com/lilinji/English or github.com/Badestrand/russian-dictionary.
// If the matching file is already present under local data/vendor, it reads from disk directly without any network traffic.
func (s *service) ImportVocabRemote(ctx context.Context, userID uint64, in ImportRemoteInput) (*ImportResultDTO, error) {
	code := normalizeCode(in.LanguageCode)
	if code == "" {
		return nil, ErrInvalidLanguageCode
	}
	canonicalURL, repoKey, repoRelPath, filename, err := ParseAllowedDatasetURL(in.SourceURL)
	if err != nil {
		return nil, err
	}
	sourceType := BookSourceGitHub
	catalogRef := canonicalURL

	var rawBytes []byte
	if s.vendor != nil {
		if localBytes, _, localErr := s.vendor.ReadVendorFile(repoKey, repoRelPath); localErr == nil {
			rawBytes = localBytes
			sourceType = BookSourceVendor
			catalogRef = repoKey + "/" + repoRelPath
		}
	}
	if rawBytes == nil {
		rawBytes, err = s.fetcher.Fetch(ctx, canonicalURL, maxUploadFileBytes)
		if err != nil {
			return nil, err
		}
	}

	parsed, err := ParseDatasetBytes(filename, rawBytes, DatasetParseOptions{
		Offset: in.Offset,
		Limit:  in.Limit,
	})
	if err != nil {
		return nil, err
	}
	bookName := strings.TrimSpace(in.BookName)
	if in.BookID == nil && bookName == "" {
		ext := filepath.Ext(filename)
		base := strings.TrimSuffix(filepath.Base(filename), ext)
		bookName = truncateRunes(strings.TrimSpace(base), 80)
	}
	return s.commitDatasetImport(ctx, userID, code, sourceType, catalogRef, in.BookID, bookName, in.DefaultTags, parsed)
}

// ImportVocabVendor imports a dataset file directly from local data/vendor without external network calls.
func (s *service) ImportVocabVendor(ctx context.Context, userID uint64, in ImportVendorInput) (*ImportResultDTO, error) {
	code := normalizeCode(in.LanguageCode)
	if code == "" {
		return nil, ErrInvalidLanguageCode
	}
	rawBytes, filename, err := s.vendor.ReadVendorFile(in.Repo, in.RelativePath)
	if err != nil {
		return nil, err
	}
	parsed, err := ParseDatasetBytes(filename, rawBytes, DatasetParseOptions{
		Offset: in.Offset,
		Limit:  in.Limit,
	})
	if err != nil {
		return nil, err
	}
	bookName := strings.TrimSpace(in.BookName)
	if in.BookID == nil && bookName == "" {
		ext := filepath.Ext(filename)
		base := strings.TrimSuffix(filepath.Base(filename), ext)
		bookName = truncateRunes(strings.TrimSpace(base), 80)
	}
	catalogRef := strings.TrimSpace(in.Repo) + "/" + strings.TrimSpace(in.RelativePath)
	return s.commitDatasetImport(ctx, userID, code, BookSourceVendor, catalogRef, in.BookID, bookName, in.DefaultTags, parsed)
}

func (s *service) commitDatasetImport(
	ctx context.Context,
	userID uint64,
	code, sourceType, catalogRef string,
	bookID *uint64,
	bookName string,
	defaultTags []string,
	parsed *DatasetParseResult,
) (*ImportResultDTO, error) {
	if err := s.ensureProfileExists(ctx, userID, code); err != nil {
		return nil, err
	}

	var targetBook *VocabBook
	var createdCount, mergedCount int

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var resolvedBookID *uint64
		if bookID != nil && *bookID > 0 {
			b, err := s.repo.FindBook(ctx, userID, *bookID)
			if err != nil {
				return err
			}
			if b.LanguageCode != code {
				return ErrInvalidWordbookLink
			}
			targetBook = b
			resolvedBookID = &b.ID
		} else if trimmedName := strings.TrimSpace(bookName); trimmedName != "" {
			b, err := s.repo.FindBookByName(ctx, userID, code, trimmedName)
			if err != nil {
				if !errors.Is(err, ErrWordbookNotFound) {
					return err
				}
				b = &VocabBook{
					UserID:       userID,
					LanguageCode: code,
					Name:         truncateRunes(trimmedName, 96),
					Description:  "",
					SourceType:   sourceType,
					CatalogCode:  truncateRunes(catalogRef, 128),
					CoverColor:   "#0284c7",
					DailyGoal:    25,
					TagsJSON:     encodeTagsJSON(defaultTags),
				}
				if err := s.repo.CreateBook(ctx, b); err != nil {
					return err
				}
			}
			targetBook = b
			resolvedBookID = &b.ID
		}

		var err error
		createdCount, mergedCount, err = s.bulkUpsertAndAttachTx(ctx, userID, code, resolvedBookID, defaultTags, parsed.Items)
		return err
	})
	if err != nil {
		return nil, err
	}

	var bookDTO *VocabBookDTO
	if targetBook != nil {
		bookDTO, err = s.buildBookDTO(ctx, userID, *targetBook)
		if err != nil {
			return nil, err
		}
	}
	return &ImportResultDTO{
		CreatedCount:   createdCount,
		MergedCount:    mergedCount,
		SkippedCount:   parsed.SkippedCount,
		TotalProcessed: createdCount + mergedCount,
		Book:           bookDTO,
	}, nil
}

// bulkUpsertAndAttachTx performs batch vocabulary creation, non-destructive metadata enrichment,
// wordbook linking, and custom tag merging inside an active database transaction.
func (s *service) bulkUpsertAndAttachTx(
	ctx context.Context,
	userID uint64,
	code string,
	bookID *uint64,
	defaultTags []string,
	rows []ParsedVocabRow,
) (createdCount int, mergedCount int, err error) {
	now := s.now().UTC()
	existingList, err := s.repo.AllVocabByLanguage(ctx, userID, code)
	if err != nil {
		return 0, 0, err
	}
	existingByTerm := make(map[string]VocabItem, len(existingList))
	for _, v := range existingList {
		existingByTerm[v.Term] = v
	}

	// Deduplicate incoming rows by exact Term while merging tags
	type consolidatedRow struct {
		row  ParsedVocabRow
		tags []string
	}
	orderedTerms := make([]string, 0, len(rows))
	byTerm := make(map[string]*consolidatedRow, len(rows))
	normDefaultTags := NormalizeTags(defaultTags)

	for _, r := range rows {
		term := strings.TrimSpace(r.Term)
		if term == "" || strings.TrimSpace(r.Meaning) == "" {
			continue
		}
		mergedRowTags := NormalizeTags(append(append([]string{}, normDefaultTags...), r.Tags...))
		if prev, ok := byTerm[term]; ok {
			prev.tags = NormalizeTags(append(prev.tags, mergedRowTags...))
			continue
		}
		orderedTerms = append(orderedTerms, term)
		byTerm[term] = &consolidatedRow{row: r, tags: mergedRowTags}
	}

	newVocabs := make([]VocabItem, 0, len(orderedTerms))
	nextRev := scheduleNextReview(StatusNew, now)

	for _, term := range orderedTerms {
		cr := byTerm[term]
		if existing, ok := existingByTerm[term]; ok {
			mergedCount++
			// Gently enrich missing phonetic/POS/example without overwriting existing mastery or user meaning
			changed := false
			if existing.Phonetic == "" && cr.row.Phonetic != "" {
				existing.Phonetic = cr.row.Phonetic
				changed = true
			}
			if existing.PartOfSpeech == "" && cr.row.PartOfSpeech != "" {
				existing.PartOfSpeech = cr.row.PartOfSpeech
				changed = true
			}
			if existing.Example == "" && cr.row.Example != "" {
				existing.Example = cr.row.Example
				changed = true
			}
			if changed {
				existingCopy := existing
				if err := s.repo.SaveVocab(ctx, &existingCopy); err != nil {
					return 0, 0, err
				}
			}
			continue
		}
		createdCount++
		newVocabs = append(newVocabs, VocabItem{
			UserID:       userID,
			LanguageCode: code,
			Term:         term,
			Phonetic:     cr.row.Phonetic,
			PartOfSpeech: cr.row.PartOfSpeech,
			Meaning:      cr.row.Meaning,
			Example:      cr.row.Example,
			Topic:        cr.row.Topic,
			Status:       StatusNew,
			Proficiency:  defaultProficiencyForStatus(StatusNew),
			NextReviewAt: &nextRev,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}

	if len(newVocabs) > 0 {
		if err := s.repo.CreateVocabBatch(ctx, newVocabs); err != nil {
			return 0, 0, err
		}
		// Reload language vocab to guarantee dialect-independent IDs for all newly inserted rows
		allNow, err := s.repo.AllVocabByLanguage(ctx, userID, code)
		if err != nil {
			return 0, 0, err
		}
		for _, v := range allNow {
			existingByTerm[v.Term] = v
		}
	}

	// Attach to target wordbook if requested
	if bookID != nil && *bookID > 0 {
		linkedIDs, err := s.repo.ListBookVocabIDs(ctx, userID, *bookID)
		if err != nil {
			return 0, 0, err
		}
		nextSort := len(linkedIDs)
		toLink := make([]VocabBookItem, 0, len(orderedTerms))
		for _, term := range orderedTerms {
			v, ok := existingByTerm[term]
			if !ok || v.ID == 0 {
				continue
			}
			if _, already := linkedIDs[v.ID]; already {
				continue
			}
			linkedIDs[v.ID] = nextSort + 1
			nextSort++
			toLink = append(toLink, VocabBookItem{
				UserID:    userID,
				BookID:    *bookID,
				VocabID:   v.ID,
				SortOrder: nextSort,
				CreatedAt: now,
			})
		}
		if err := s.repo.CreateBookItemsBatch(ctx, toLink); err != nil {
			return 0, 0, err
		}
	}

	// Merge custom tags in batch
	existingTags, err := s.repo.ListVocabTagPairs(ctx, userID, code)
	if err != nil {
		return 0, 0, err
	}
	type tagKey struct {
		vocabID uint64
		lower   string
	}
	hasTag := make(map[tagKey]bool, len(existingTags))
	tagCounts := make(map[uint64]int)
	for _, et := range existingTags {
		hasTag[tagKey{vocabID: et.VocabID, lower: strings.ToLower(et.Tag)}] = true
		tagCounts[et.VocabID]++
	}

	var newTagRows []VocabItemTag
	for _, term := range orderedTerms {
		cr := byTerm[term]
		if len(cr.tags) == 0 {
			continue
		}
		v, ok := existingByTerm[term]
		if !ok || v.ID == 0 {
			continue
		}
		for _, tg := range cr.tags {
			if tagCounts[v.ID] >= 12 {
				break
			}
			k := tagKey{vocabID: v.ID, lower: strings.ToLower(tg)}
			if hasTag[k] {
				continue
			}
			hasTag[k] = true
			tagCounts[v.ID]++
			newTagRows = append(newTagRows, VocabItemTag{
				UserID:       userID,
				LanguageCode: code,
				VocabID:      v.ID,
				Tag:          tg,
				CreatedAt:    now,
			})
		}
	}
	if err := s.repo.CreateVocabTagsBatch(ctx, newTagRows); err != nil {
		return 0, 0, err
	}
	return createdCount, mergedCount, nil
}

// BuildStudySession selects and orders flashcards for a focused study round.
func (s *service) BuildStudySession(ctx context.Context, userID uint64, q StudySessionQuery) (*StudySessionDTO, error) {
	code := normalizeCode(q.LanguageCode)
	if code == "" {
		return nil, ErrInvalidLanguageCode
	}
	mode := q.Mode
	if mode == "" {
		mode = StudyModeDueAndNew
	}
	limit := q.Limit

	var bookDTO *VocabBookDTO
	if q.BookID > 0 {
		b, err := s.repo.FindBook(ctx, userID, q.BookID)
		if err != nil {
			return nil, err
		}
		if b.LanguageCode != code {
			return nil, ErrInvalidWordbookLink
		}
		bookDTO, err = s.buildBookDTO(ctx, userID, *b)
		if err != nil {
			return nil, err
		}
		if limit <= 0 {
			limit = bookDTO.DailyGoal
		}
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	scoped, err := s.repo.ListVocabScoped(ctx, VocabFilter{
		UserID:       userID,
		LanguageCode: code,
		BookID:       q.BookID,
		Tag:          strings.TrimSpace(q.Tag),
	})
	if err != nil {
		return nil, err
	}

	now := s.now()
	var dueReview, brandNew, others []VocabItem
	dueTotal := 0
	newTotal := 0

	for _, v := range scoped {
		isDue := IsVocabDue(v, now)
		if isDue {
			dueTotal++
		}
		if v.Status == StatusNew {
			newTotal++
			brandNew = append(brandNew, v)
		} else if isDue {
			dueReview = append(dueReview, v)
		} else {
			others = append(others, v)
		}
	}

	sort.SliceStable(dueReview, func(i, j int) bool {
		ti, tj := dueReview[i].NextReviewAt, dueReview[j].NextReviewAt
		if ti != nil && tj != nil && !ti.Equal(*tj) {
			return ti.Before(*tj)
		}
		return dueReview[i].Proficiency < dueReview[j].Proficiency
	})
	sort.SliceStable(others, func(i, j int) bool {
		return others[i].Proficiency < others[j].Proficiency
	})

	var chosen []VocabItem
	switch mode {
	case StudyModeDueOnly:
		chosen = append(chosen, dueReview...)
		chosen = append(chosen, brandNew...)
	case StudyModeNewOnly:
		chosen = append(chosen, brandNew...)
	case StudyModeAll:
		chosen = append(chosen, dueReview...)
		chosen = append(chosen, brandNew...)
		chosen = append(chosen, others...)
	default: // StudyModeDueAndNew
		chosen = append(chosen, dueReview...)
		chosen = append(chosen, brandNew...)
	}
	if len(chosen) > limit {
		chosen = chosen[:limit]
	}

	dtos, err := s.hydrateVocabDTOs(ctx, userID, chosen, now)
	if err != nil {
		return nil, err
	}
	return &StudySessionDTO{
		Mode:         mode,
		Limit:        limit,
		DueTotal:     dueTotal,
		NewTotal:     newTotal,
		TotalInScope: len(scoped),
		Book:         bookDTO,
		Items:        dtos,
	}, nil
}

func dedupeUint64(in []uint64) []uint64 {
	seen := make(map[uint64]bool, len(in))
	out := make([]uint64, 0, len(in))
	for _, v := range in {
		if v > 0 && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
