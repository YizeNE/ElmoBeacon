package handler

import (
	"ElmoBeacon/service"
	"context"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// Shutdown is called when the app quits; it cancels any running
// capture and restores the temporary system proxy settings.
func (a *App) Shutdown(ctx context.Context) {
	service.ShutdownCapture()
}
