// Package app is the composition root: it builds every repository, service
// and module, wires the ports between modules and mounts the HTTP routes.
// This is the only place that knows about all modules.
package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/buildinfo"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/modules/ai"
	"github.com/all3n/alcor-learn/server/internal/modules/auth"
	"github.com/all3n/alcor-learn/server/internal/modules/content"
	"github.com/all3n/alcor-learn/server/internal/modules/dashboard"
	"github.com/all3n/alcor-learn/server/internal/modules/english1000h"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/all3n/alcor-learn/server/internal/modules/language"
	"github.com/all3n/alcor-learn/server/internal/modules/learning"
	"github.com/all3n/alcor-learn/server/internal/modules/mastery"
	"github.com/all3n/alcor-learn/server/internal/modules/plugins"
	"github.com/all3n/alcor-learn/server/internal/modules/speech"
	"github.com/all3n/alcor-learn/server/internal/modules/study"
	"github.com/all3n/alcor-learn/server/internal/modules/textbook"
	"github.com/all3n/alcor-learn/server/internal/modules/user"
	"github.com/all3n/alcor-learn/server/internal/pkg/authn"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/all3n/alcor-learn/server/internal/webui"
)

// Services exposes the wired services (used by CLI commands such as seed).
type Services struct {
	Users        user.Service
	Knowledge    knowledge.Service
	Language     language.Service
	Learning     learning.Service
	Mastery      mastery.Service
	Plugins      plugins.Service
	Content      content.Service
	AI           *ai.Service
	Study        *study.Service
	Speech       *speech.Service
	Textbooks    textbook.Service
	English1000h english1000h.Service
}

// App holds the wired application.
type App struct {
	Config        *config.Config
	DB            *gorm.DB
	Logger        *slog.Logger
	Services      Services
	Tokens        *authn.TokenManager
	modules       []module.Module
	graph         *knowledge.GraphService
	dash          *dashboard.Service
	contentRunner *content.Runner
	pluginUpdater *plugins.Updater
}

// Option customizes optional external adapters during application wiring (e.g. in integration tests).
type Option func(*appOptions)

type appOptions struct {
	datasetFetcher  language.DatasetFetcher
	textbookFetcher textbook.TextbookFetcher
	english1000hLLM english1000h.LLMCompleter
}

// WithLanguageDatasetFetcher overrides the remote dataset fetcher used by the language module.
func WithLanguageDatasetFetcher(f language.DatasetFetcher) Option {
	return func(o *appOptions) { o.datasetFetcher = f }
}

// WithTextbookFetcher overrides the remote ChinaTextbook fetcher used by the textbook module.
func WithTextbookFetcher(f textbook.TextbookFetcher) Option {
	return func(o *appOptions) { o.textbookFetcher = f }
}

// WithEnglish1000hLLM overrides the LLM completer used by english1000h in tests.
func WithEnglish1000hLLM(c english1000h.LLMCompleter) Option {
	return func(o *appOptions) { o.english1000hLLM = c }
}

// New wires the application. It does not run migrations.
func New(cfg *config.Config, db *gorm.DB, logger *slog.Logger, opts ...Option) *App {
	var ao appOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&ao)
		}
	}
	tx := database.NewTransactor(db)

	users := user.NewService(user.NewRepository(db), tx)
	knowledgeRepo := knowledge.NewRepository(db)
	know := knowledge.NewService(knowledgeRepo, tx)
	lang := language.NewService(language.NewRepository(db), tx, language.WithDatasetFetcher(ao.datasetFetcher), language.WithVendorDir(config.ResolveVendorDir(cfg.Datasets.VendorDir)))
	learn := learning.NewService(learning.NewRepository(db), know, tx, time.Local)
	textbooks := textbook.NewService(
		textbook.NewRepository(db),
		textbookKnowledgeAdapter{know: know},
		textbookLearningAdapter{learning: learn},
		textbook.WithVendorDir(config.ResolveVendorDir(cfg.Datasets.VendorDir)),
		textbook.WithFetcher(ao.textbookFetcher),
	)
	mast := mastery.NewService(mastery.NewRepository(db), know, tx)
	graph := knowledge.NewGraphService(knowledgeRepo, mast)
	dash := dashboard.NewService(know, learn, mast, users)
	tokens := authn.NewTokenManager(cfg.Auth.JWTSecret, cfg.Auth.TokenTTL)
	hostVersion, _ := plugins.ParseVersion(cfg.Plugins.HostVersion)
	trust, _ := plugins.DecodeTrustStore(cfg.Plugins.TrustedKeys)
	registries := make(map[string]plugins.Registry, len(cfg.Plugins.Registries))
	for name, baseURL := range cfg.Plugins.Registries {
		registries[name] = plugins.HTTPRegistry{BaseURL: baseURL}
	}
	pluginService := plugins.NewService(plugins.NewRepository(db), tx, plugins.Verifier{Trust: trust, HostVersion: hostVersion, ABI: cfg.Plugins.ABI, Catalog: plugins.NewCatalog()}, cfg.Plugins.Directory, cfg.Plugins.Enabled, registries)
	contentRepo := content.NewRepository(db)
	fetcher := content.NewSafeFetcher(nil, cfg.Content.SyncTimeout)
	sources := content.NewRegistry(pluginService, map[string]content.Source{content.BuiltinFeed: content.NewFeedSource(fetcher), content.BuiltinArxiv: content.NewArxivSource(fetcher)})
	contentService := content.NewService(contentRepo, tx, sources, cfg.Content.SyncTimeout, cfg.Content.Lease)
	contentRunner := content.NewRunner(contentRepo, contentService, cfg.Content.ScanInterval, cfg.Content.Concurrency, func(message string, values ...any) { logger.Error(message, values...) })
	pluginUpdater := plugins.NewUpdater(pluginService, cfg.Plugins.UpdateInterval, func(message string, values ...any) { logger.Warn(message, values...) })
	aiService := ai.NewService(ai.NewRepository(db), tx, cfg, ai.ContextBuilder{Users: users, Dashboard: dash, Languages: lang, Knowledge: know, Mastery: mast}, ai.LearningWriter{Learning: learn, Knowledge: know}, ai.Client{}, ai.KnowledgePlans{Knowledge: know})
	studyService := study.NewService(study.NewRepository(db), tx, cfg, study.ContextBuilder{Knowledge: know, Users: users}, know, learn, ai.Client{})
	speechService := speech.NewService(speech.NewRepository(db), cfg.Speech, language.NewRepository(db), speech.NewProviders(cfg.Speech, nil))
	var llmCompleter english1000h.LLMCompleter = ai.Client{}
	if ao.english1000hLLM != nil {
		llmCompleter = ao.english1000hLLM
	}
	e1000hService := english1000h.NewService(
		english1000h.NewRepository(db),
		cfg,
		llmCompleter,
		english1000hLearningAdapter{learning: learn},
		english1000hVocabAdapter{lang: lang},
		english1000h.WithVendorDir(config.ResolveVendorDir(cfg.Datasets.VendorDir)),
	)

	a := &App{
		Config: cfg, DB: db, Logger: logger, Tokens: tokens,
		Services: Services{Users: users, Knowledge: know, Language: lang, Learning: learn, Mastery: mast, Plugins: pluginService, Content: contentService, AI: aiService, Study: studyService, Speech: speechService, Textbooks: textbooks, English1000h: e1000hService},
		graph:    graph, dash: dash, contentRunner: contentRunner, pluginUpdater: pluginUpdater,
	}
	// Register new modules here.
	a.modules = []module.Module{
		auth.NewModule(users, tokens, auth.Options{AllowRegister: cfg.Auth.AllowRegister}),
		user.NewModule(users),
		knowledge.NewModule(know, graph),
		study.NewModule(studyService),
		language.NewModule(lang),
		english1000h.NewModule(e1000hService),
		speech.NewModule(speechService),
		textbook.NewModule(textbooks),
		learning.NewModule(learn),
		mastery.NewModule(mast),
		dashboard.NewModule(dash),
		plugins.NewModule(pluginService),
		content.NewModule(contentService, contentLogAdapter{learning: learn}),
		ai.NewModule(aiService),
	}
	return a
}

type contentLogAdapter struct{ learning learning.Service }

func (a contentLogAdapter) CreateFromContent(ctx context.Context, userID uint64, item content.Item, pointIDs []uint64, duration int) (any, error) {
	logType := "reading"
	switch item.ContentType {
	case "video":
		logType = "video"
	case "course":
		logType = "course"
	case "practice":
		logType = "practice"
	}
	return a.learning.Create(ctx, userID, learning.LogInput{Title: item.Title, Type: logType, DurationMinutes: duration, Content: item.Summary, ResourceURL: item.URL, PointIDs: pointIDs})
}

type textbookKnowledgeAdapter struct{ know knowledge.Service }

func (a textbookKnowledgeAdapter) ListDomainsForUser(ctx context.Context, userID uint64) ([]textbook.KnowledgeDomainInfo, error) {
	ds, err := a.know.ListDomainsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]textbook.KnowledgeDomainInfo, 0, len(ds))
	for _, d := range ds {
		out = append(out, textbook.KnowledgeDomainInfo{ID: d.ID, Name: d.Name})
	}
	return out, nil
}

type textbookLearningAdapter struct{ learning learning.Service }

func (a textbookLearningAdapter) CreateReadingLog(ctx context.Context, userID uint64, title string, durationMinutes int, content, resourceURL string, pointIDs []uint64) (any, error) {
	return a.learning.Create(ctx, userID, learning.LogInput{
		Title:           title,
		Type:            learning.TypeReading,
		DurationMinutes: durationMinutes,
		Content:         content,
		ResourceURL:     resourceURL,
		PointIDs:        pointIDs,
	})
}

type english1000hLearningAdapter struct{ learning learning.Service }

func (a english1000hLearningAdapter) CreateStudyLog(ctx context.Context, userID uint64, logType, title string, durationMinutes int, content, resourceURL string) (uint64, error) {
	created, err := a.learning.Create(ctx, userID, learning.LogInput{
		Title:           title,
		Type:            logType,
		DurationMinutes: durationMinutes,
		Content:         content,
		ResourceURL:     resourceURL,
	})
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

type english1000hVocabAdapter struct{ lang language.Service }

func (a english1000hVocabAdapter) QuickAddEnglishVocab(ctx context.Context, userID uint64, in english1000h.QuickAddVocabInput) (any, error) {
	var bookIDs []uint64
	if in.BookID != nil && *in.BookID > 0 {
		bookIDs = []uint64{*in.BookID}
	}
	req := language.VocabInput{
		LanguageCode: "en",
		Term:         in.Term,
		Phonetic:     in.Phonetic,
		Meaning:      in.Meaning,
		Example:      in.Example,
		Topic:        "1000小时",
		Tags:         in.Tags,
		BookIDs:      bookIDs,
	}
	item, err := a.lang.CreateVocab(ctx, userID, req)
	if errors.Is(err, language.ErrProfileNotFound) {
		if _, pErr := a.lang.SaveProfile(ctx, userID, "en", language.ProfileInput{LanguageCode: "en"}); pErr != nil {
			return nil, pErr
		}
		return a.lang.CreateVocab(ctx, userID, req)
	}
	return item, err
}

func (a *App) RunBackground(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	errCh := make(chan error, 2)
	started := 0
	if a.Config.Content.Enabled {
		started++
		go func() { errCh <- a.contentRunner.Run(runCtx) }()
	}
	if a.Config.Plugins.Enabled {
		started++
		go func() { errCh <- a.pluginUpdater.Run(runCtx) }()
	}
	if started == 0 {
		<-ctx.Done()
		return nil
	}
	select {
	case <-ctx.Done():
		cancel()
		for range started {
			if err := <-errCh; err != nil {
				a.Logger.Warn("background runner stopped with error", "error", err)
			}
		}
		return nil
	case err := <-errCh:
		cancel()
		return err
	}
}

// Bootstrap performs idempotent start-up tasks such as creating the first admin.
func (a *App) Bootstrap(ctx context.Context) error {
	b := a.Config.Bootstrap
	created, err := a.Services.Users.EnsureAdmin(ctx, b.AdminUsername, b.AdminPassword, b.AdminEmail)
	if err != nil {
		return err
	}
	if created {
		a.Logger.Info("bootstrap admin created", "username", b.AdminUsername)
	}
	return nil
}

// Handler builds the HTTP handler.
func (a *App) Handler() http.Handler {
	switch a.Config.Server.Mode {
	case "release":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
	r := gin.New()
	r.ContextWithFallback = true
	_ = r.SetTrustedProxies(nil)
	r.Use(middleware.RequestID(), middleware.Recovery(a.Logger), middleware.AccessLog(a.Logger),
		middleware.CORS(a.Config.Server.CORSOrigins))

	r.GET("/healthz", a.health)

	api := r.Group("/api/v1")
	api.GET("/version", func(c *gin.Context) { httpx.OK(c, buildinfo.Get()) })
	authed := api.Group("", middleware.Authenticate(a.Tokens, a.Services.Users))
	routes := module.Routes{
		Public: api,
		Authed: authed,
		Admin:  authed.Group("/admin", middleware.RequireAdmin()),
	}
	for _, m := range a.modules {
		m.RegisterRoutes(routes)
		a.Logger.Debug("module registered", "module", m.Name())
	}

	if a.Config.Server.ServeWeb {
		r.NoRoute(webui.Handler())
	} else {
		r.NoRoute(func(c *gin.Context) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "not_found", "message": "接口不存在"}})
		})
	}
	return r
}

func (a *App) health(c *gin.Context) {
	sqlDB, err := a.DB.DB()
	if err == nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		err = sqlDB.PingContext(ctx)
	}
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "down", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "version": buildinfo.Version})
}
