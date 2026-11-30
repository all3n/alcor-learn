// Package cli implements the `alcor` command line: serve, migrate, seed, version.
package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/app"
	"github.com/all3n/alcor-learn/server/internal/buildinfo"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/seed"
)

// Execute runs the root command.
func Execute() error {
	var cfgPath string
	root := &cobra.Command{
		Use:           "alcor",
		Short:         "Alcor Learn — 个人学习档案与知识图谱",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().StringVarP(&cfgPath, "config", "c", os.Getenv("ALCOR_CONFIG"), "配置文件路径 (YAML)")
	root.AddCommand(serveCmd(&cfgPath), migrateCmd(&cfgPath), seedCmd(&cfgPath), versionCmd())
	return root.Execute()
}

type env struct {
	cfg    *config.Config
	db     *gorm.DB
	logger *slog.Logger
}

func load(cfgPath string) (*env, error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	logger := newLogger(cfg.Log)
	slog.SetDefault(logger)
	db, err := database.Open(cfg.Database)
	if err != nil {
		return nil, err
	}
	return &env{cfg: cfg, db: db, logger: logger}, nil
}

func newLogger(c config.LogConfig) *slog.Logger {
	var level slog.Level
	if err := level.UnmarshalText([]byte(c.Level)); err != nil {
		level = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{Level: level}
	if strings.EqualFold(c.Format, "json") {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}

func serveCmd(cfgPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "启动 HTTP 服务",
		RunE: func(cmd *cobra.Command, _ []string) error {
			e, err := load(*cfgPath)
			if err != nil {
				return err
			}
			defer database.Close(e.db)

			if e.cfg.Database.AutoMigrate {
				if err := migration.New(e.db).Up(); err != nil {
					return fmt.Errorf("auto migrate: %w", err)
				}
			}
			a := app.New(e.cfg, e.db, e.logger)
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if err := a.Bootstrap(ctx); err != nil {
				return fmt.Errorf("bootstrap: %w", err)
			}

			srv := &http.Server{
				Addr:         e.cfg.Server.Addr,
				Handler:      a.Handler(),
				ReadTimeout:  e.cfg.Server.ReadTimeout,
				WriteTimeout: e.cfg.Server.WriteTimeout,
			}
			errCh := make(chan error, 1)
			go func() {
				e.logger.Info("server listening", "addr", srv.Addr, "version", buildinfo.Version,
					"db", e.cfg.Database.Driver)
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					errCh <- err
				}
				close(errCh)
			}()

			select {
			case err := <-errCh:
				return err
			case <-ctx.Done():
			}
			e.logger.Info("shutting down")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), e.cfg.Server.ShutdownTimeout)
			defer cancel()
			return srv.Shutdown(shutdownCtx)
		},
	}
}

func migrateCmd(cfgPath *string) *cobra.Command {
	cmd := &cobra.Command{Use: "migrate", Short: "数据库迁移"}
	withMigrator := func(fn func(*migration.Migrator, *cobra.Command, []string) error) func(*cobra.Command, []string) error {
		return func(c *cobra.Command, args []string) error {
			e, err := load(*cfgPath)
			if err != nil {
				return err
			}
			defer database.Close(e.db)
			return fn(migration.New(e.db), c, args)
		}
	}
	up := &cobra.Command{
		Use: "up [id]", Short: "应用全部（或到指定 id 为止的）待执行迁移", Args: cobra.MaximumNArgs(1),
		RunE: withMigrator(func(m *migration.Migrator, c *cobra.Command, args []string) error {
			if len(args) == 1 {
				return m.UpTo(args[0])
			}
			return m.Up()
		}),
	}
	down := &cobra.Command{
		Use: "down [id]", Short: "回滚最近一次迁移（或回滚到指定 id）", Args: cobra.MaximumNArgs(1),
		RunE: withMigrator(func(m *migration.Migrator, c *cobra.Command, args []string) error {
			if len(args) == 1 {
				return m.DownTo(args[0])
			}
			return m.Down()
		}),
	}
	status := &cobra.Command{
		Use: "status", Short: "查看迁移状态",
		RunE: withMigrator(func(m *migration.Migrator, c *cobra.Command, _ []string) error {
			list, err := m.Status(c.Context())
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(c.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tSTATUS")
			for _, s := range list {
				state := "pending"
				if s.Applied {
					state = "applied"
				}
				fmt.Fprintf(w, "%s\t%s\n", s.ID, state)
			}
			return w.Flush()
		}),
	}
	cmd.AddCommand(up, down, status)
	return cmd
}

func seedCmd(cfgPath *string) *cobra.Command {
	var username string
	cmd := &cobra.Command{
		Use:   "seed-demo",
		Short: "写入演示数据（知识领域、知识点、关系、学习记录与评估）",
		RunE: func(cmd *cobra.Command, _ []string) error {
			e, err := load(*cfgPath)
			if err != nil {
				return err
			}
			defer database.Close(e.db)
			if err := migration.New(e.db).Up(); err != nil {
				return err
			}
			a := app.New(e.cfg, e.db, e.logger)
			if err := a.Bootstrap(cmd.Context()); err != nil {
				return err
			}
			if username == "" {
				username = e.cfg.Bootstrap.AdminUsername
			}
			return seed.Demo(cmd.Context(), a.Services, username, e.logger)
		},
	}
	cmd.Flags().StringVar(&username, "user", "", "学习记录归属的用户名（默认 bootstrap 管理员）")
	return cmd
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "打印版本信息",
		Run: func(cmd *cobra.Command, _ []string) {
			i := buildinfo.Get()
			fmt.Fprintf(cmd.OutOrStdout(), "alcor %s (commit %s, built %s, %s)\n", i.Version, i.Commit, i.BuildTime, i.GoVersion)
		},
	}
}
