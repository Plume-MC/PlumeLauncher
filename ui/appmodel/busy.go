package appmodel

// HasBusyWork reports whether closing the launcher would interrupt
// work: a running install/launch operation or a JDK download. The
// window-close guard asks before destroying either (Fase 11).
func (a *App) HasBusyWork() bool {
	if a.PackInstall != nil && a.PackInstall.Peek().Active {
		return true
	}
	if a.Content != nil && a.Content.Peek().Busy {
		return true
	}
	if a.transferBusy || (a.ImportJob != nil && a.ImportJob.Peek().Active) {
		return true
	}
	if a.Home != nil && a.Home.Registry != nil && a.Home.Registry.HasActive() {
		return true
	}
	return a.System != nil && a.System.HasActiveJavaDownload()
}
