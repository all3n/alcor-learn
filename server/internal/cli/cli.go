// Package cli implements the `alcor` command line: serve, migrate, seed, version.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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
	root.AddCommand(serveCmd(&cfgPath), migrateCmd(&cfgPath), seedCmd(&cfgPath), pluginCmd(&cfgPath), contentCmd(&cfgPath), versionCmd())
	return root.Execute()
}

func pluginCmd(cfgPath *string) *cobra.Command {
	root := &cobra.Command{Use: "plugin", Short: "管理签名 WASM 插件"}
	withService := func(fn func(*cobra.Command, app.Services, []string) error) func(*cobra.Command, []string) error {
		return func(cmd *cobra.Command, args []string) error {
			e, err := load(*cfgPath)
			if err != nil {
				return err
			}
			defer database.Close(e.db)
			if err := migration.New(e.db).Up(); err != nil {
				return err
			}
			return fn(cmd, app.New(e.cfg, e.db, e.logger).Services, args)
		}
	}
	printJSON := func(cmd *cobra.Command, value any) error {
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	}
	root.AddCommand(&cobra.Command{Use: "list", Short: "列出已安装插件", RunE: withService(func(cmd *cobra.Command, services app.Services, _ []string) error {
		values, err := services.Plugins.List(cmd.Context())
		if err != nil {
			return err
		}
		return printJSON(cmd, values)
	})})
	var approve bool
	install := &cobra.Command{Use: "install <directory>", Args: cobra.ExactArgs(1), Short: "从本地签名包安装插件", RunE: withService(func(cmd *cobra.Command, services app.Services, args []string) error {
		value, err := services.Plugins.InstallDirectory(cmd.Context(), args[0], approve, 0, "")
		if err != nil {
			return err
		}
		return printJSON(cmd, value)
	})}
	install.Flags().BoolVar(&approve, "approve", false, "批准权限并立即激活")
	root.AddCommand(install)
	var registryApprove bool
	installRegistry := &cobra.Command{Use: "install-registry <registry> <plugin-id> <version>", Args: cobra.ExactArgs(3), Short: "从受信任仓库下载并安装插件", RunE: withService(func(cmd *cobra.Command, services app.Services, args []string) error {
		value, err := services.Plugins.InstallFromRegistry(cmd.Context(), args[0], args[1], args[2], registryApprove, 0)
		if err != nil {
			return err
		}
		return printJSON(cmd, value)
	})}
	installRegistry.Flags().BoolVar(&registryApprove, "approve", false, "批准权限并立即激活")
	root.AddCommand(installRegistry)
	root.AddCommand(&cobra.Command{Use: "check-update <plugin-id>", Args: cobra.ExactArgs(1), Short: "按更新策略检查可用版本", RunE: withService(func(cmd *cobra.Command, services app.Services, args []string) error {
		entry, found, err := services.Plugins.CheckUpdate(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		return printJSON(cmd, map[string]any{"available": found, "update": entry})
	})})
	for _, enabled := range []bool{true, false} {
		state := enabled
		name := "disable"
		if state {
			name = "enable"
		}
		root.AddCommand(&cobra.Command{Use: name + " <plugin-id>", Args: cobra.ExactArgs(1), RunE: withService(func(cmd *cobra.Command, services app.Services, args []string) error {
			value, err := services.Plugins.SetEnabled(cmd.Context(), args[0], state)
			if err != nil {
				return err
			}
			return printJSON(cmd, value)
		})})
	}
	root.AddCommand(&cobra.Command{Use: "policy <plugin-id> <manual|patch|minor>", Args: cobra.ExactArgs(2), Short: "设置自动更新范围", RunE: withService(func(cmd *cobra.Command, services app.Services, args []string) error {
		value, err := services.Plugins.SetUpdatePolicy(cmd.Context(), args[0], args[1])
		if err != nil {
			return err
		}
		return printJSON(cmd, value)
	})})
	root.AddCommand(&cobra.Command{Use: "rollback <plugin-id>", Args: cobra.ExactArgs(1), Short: "回滚到上一个可用版本", RunE: withService(func(cmd *cobra.Command, services app.Services, args []string) error {
		value, err := services.Plugins.Rollback(cmd.Context(), args[0], 0)
		if err != nil {
			return err
		}
		return printJSON(cmd, value)
	})})
	root.AddCommand(&cobra.Command{Use: "uninstall <plugin-id>", Args: cobra.ExactArgs(1), Short: "卸载未被引用的插件", RunE: withService(func(cmd *cobra.Command, services app.Services, args []string) error {
		return services.Plugins.Uninstall(cmd.Context(), args[0], 0)
	})})
	return root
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
			backgroundErr := make(chan error, 1)
			go func() { backgroundErr <- a.RunBackground(ctx) }()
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
				stop()
				return err
			case err := <-backgroundErr:
				if err != nil {
					stop()
					return err
				}
			case <-ctx.Done():
			}
			e.logger.Info("shutting down")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), e.cfg.Server.ShutdownTimeout)
			defer cancel()
			return srv.Shutdown(shutdownCtx)
		},
	}
}

func contentCmd(cfgPath *string) *cobra.Command {
	root := &cobra.Command{Use: "content", Short: "管理外部学习内容"}
	root.AddCommand(&cobra.Command{Use: "sync <channel-id>", Args: cobra.ExactArgs(1), Short: "立即同步一个内容渠道", RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil || id == 0 {
			return fmt.Errorf("channel-id must be a positive integer")
		}
		e, err := load(*cfgPath)
		if err != nil {
			return err
		}
		defer database.Close(e.db)
		if err := migration.New(e.db).Up(); err != nil {
			return err
		}
		run, err := app.New(e.cfg, e.db, e.logger).Services.Content.Sync(cmd.Context(), id, "manual")
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		return encoder.Encode(run)
	}})
	return root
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
