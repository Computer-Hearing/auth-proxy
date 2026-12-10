package routes

import (
	"context"
	"log/slog"
	"sync/atomic"
)

type Manager struct {
	repo   *Repository
	build  Builder
	logger *slog.Logger
	engine atomic.Pointer[Engine]
}

func NewManager(ctx context.Context, repo *Repository, build Builder, logger *slog.Logger) (*Manager, error) {
	m := &Manager{repo: repo, build: build, logger: logger}
	if err := m.Reload(ctx); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) Reload(ctx context.Context) error {
	list, err := m.repo.ListEnabled(ctx)
	if err != nil {
		return err
	}
	engine, err := NewEngine(list, m.build)
	if err != nil {
		return err
	}
	m.engine.Store(engine)
	if m.logger != nil {
		m.logger.Info("routes reloaded", "count", engine.Len())
	}
	return nil
}

func (m *Manager) Match(host, path string) (*Rule, bool) {
	return m.engine.Load().Match(host, path)
}

func (m *Manager) HasHost(host string) bool {
	return m.engine.Load().HasHost(host)
}

func (m *Manager) Engine() *Engine {
	return m.engine.Load()
}
