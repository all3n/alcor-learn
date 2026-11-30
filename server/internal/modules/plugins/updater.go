package plugins

import (
	"context"
	"time"
)

type Updater struct {
	service  Service
	interval time.Duration
	logger   func(string, ...any)
}

func NewUpdater(service Service, interval time.Duration, logger func(string, ...any)) *Updater {
	if interval <= 0 {
		interval = 6 * time.Hour
	}
	if logger == nil {
		logger = func(string, ...any) {}
	}
	return &Updater{service: service, interval: interval, logger: logger}
}

func (u *Updater) Run(ctx context.Context) error {
	ticker := time.NewTicker(u.interval)
	defer ticker.Stop()
	for {
		if err := u.scan(ctx); err != nil && ctx.Err() == nil {
			u.logger("plugin update scan failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (u *Updater) scan(ctx context.Context) error {
	installations, err := u.service.List(ctx)
	if err != nil {
		return err
	}
	for _, installation := range installations {
		if installation.UpdatePolicy == UpdateManual || installation.Registry == "" {
			continue
		}
		if _, applied, err := u.service.ApplyUpdate(ctx, installation.PluginID, 0); err != nil {
			u.logger("plugin auto update skipped", "plugin_id", installation.PluginID, "error", err)
		} else if applied {
			u.logger("plugin auto update applied", "plugin_id", installation.PluginID)
		}
	}
	return nil
}
